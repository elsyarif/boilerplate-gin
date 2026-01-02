package rmqp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"os"

	"fmt"
	"log"
	"time"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/furdarius/rabbitroutine"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	_defaultWaitTime = 5 * time.Second
	_defaultAttempts = 10
	_defaultTimeout  = 2 * time.Second
)

var (
	DataQueue chan amqp.Delivery
)

func init() {
	DataQueue = make(chan amqp.Delivery)
}

type ServerRabbitMQ interface {
	Publish(ctx context.Context, routingKey, memType string, body []byte) error
	PublishWithDelayHeader(ctx context.Context, queueName, memType string, body []byte, correlationId string, headers *map[string]interface{}) error
	Consumer(ctx context.Context)
	Notify() <-chan error
	Shutdown() error
}

type Server struct {
	cfg              *config.Config
	Connection       *rabbitroutine.Connector
	ConsumerExchange string
	RetryPublisher   *rabbitroutine.RetryPublisher
	stop             chan struct{}
	error            chan error
	timeout          time.Duration
}

func NewServer(ctx context.Context, cfg *config.Config, consumerExchange string) (ServerRabbitMQ, error) {
	server := &Server{
		cfg:              cfg,
		ConsumerExchange: consumerExchange,
		timeout:          _defaultTimeout,
		error:            make(chan error),
		stop:             make(chan struct{}),
	}

	go func() {
		err := server.connect(ctx)
		if err != nil {
			server.error <- err
		}
	}()

	return server, nil
}

func (s *Server) connect(ctx context.Context) error {
	log.Println("Rabbit connection called")

	conn := rabbitroutine.NewConnector(rabbitroutine.Config{
		ReconnectAttempts: 2000,
		Wait:              5 * time.Second,
	})

	conn.AddRetriedListener(func(r rabbitroutine.Retried) {
		log.Printf("try to connect to RabbitMQ: attempt=%d, error=\"%v\"",
			r.ReconnectAttempt, r.Error)
	})

	conn.AddDialedListener(func(_ rabbitroutine.Dialed) {
		log.Printf("RabbitMQ connection successfully established")
	})

	conn.AddAMQPNotifiedListener(func(n rabbitroutine.AMQPNotified) {
		log.Printf("RabbitMQ error received: %v", n.Error)
	})

	pool := rabbitroutine.NewPool(conn)
	ensurePub := rabbitroutine.NewEnsurePublisher(pool)
	pub := rabbitroutine.NewRetryPublisher(
		ensurePub,
		rabbitroutine.PublishMaxAttemptsSetup(16),
		rabbitroutine.PublishDelaySetup(rabbitroutine.LinearDelay(time.Duration(s.cfg.RMQ.XDelay)*time.Millisecond)),
	)

	s.RetryPublisher = pub
	s.Connection = conn

	go func() {
		var err error
		if s.cfg.RMQ.UseSSL && s.cfg.RMQ.CertPath != "" {
			log.Println("Waiting for connection using ssl", s.cfg.RMQ.UrlSSL)
			tlsConfig := setTlsConfig(s.cfg)
			err = conn.DialConfig(ctx, s.cfg.RMQ.UrlSSL, amqp.Config{
				Heartbeat:       10 * time.Second,
				TLSClientConfig: tlsConfig,
			})
		} else {
			log.Println("Waiting for connection", s.cfg.RMQ.Url)
			err = conn.DialConfig(ctx, s.cfg.RMQ.Url, amqp.Config{
				Heartbeat: 10 * time.Second,
			})
		}
		if err != nil {
			log.Printf("error dialing: %s", err)
			s.error <- err
		}
	}()

	go func() {
		err := conn.StartMultipleConsumers(ctx, s, 1)
		if err != nil {
			log.Printf("error starting multiple consumers: %s", err)
			s.error <- err
		}
	}()

	log.Println("RabbitMQ connections success")
	return nil
}

func (s *Server) Publish(ctx context.Context, routingKey, memType string, body []byte) error {
	ch, err := s.Connection.Channel(ctx)
	if err != nil {
		return err
	}
	defer ch.Close()

	return ch.PublishWithContext(ctx,
		s.ConsumerExchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  memType,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		})
}

func (s *Server) PublishWithDelayHeader(ctx context.Context, routingKey, memType string, body []byte, correlationId string, headers *map[string]interface{}) error {
	ch, err := s.Connection.Channel(ctx)
	if err != nil {
		return err
	}
	defer ch.Close()

	header := amqp.Table{
		"x-retry": 1,
	}

	if headers != nil {
		for key, value := range *headers {
			header[key] = value
		}
	}

	return ch.PublishWithContext(ctx,
		s.ConsumerExchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:   memType,
			DeliveryMode:  amqp.Persistent,
			CorrelationId: correlationId,
			Timestamp:     time.Now(),
			Body:          body,
			Headers:       header,
		})
}

func (s *Server) Consumer(ctx context.Context) {
	log.Println("Consumer called")
	ch, err := s.Connection.Channel(ctx)
	if err != nil {
		log.Printf("error getting channel: %s", err)
		return
	}

	//x := s.cfg.RMQ.Queue + "-" + s.cfg.RMQ.VMName
	x := s.cfg.RMQ.QueueName

	mesg, err := ch.Consume(
		x,
		"",    // Consumer tag - string kosong akan menyebabkan server membuat tag consumer secara otomatis
		false, // Auto-Acknowledge - secara otomatis mengirimkan acknowledgment setelah menerima pesan
		false, // Exclusive - false berarti consumer tidak eksklusif untuk queue ini
		false, // No-Local - false berarti menerima pesan yang dipublish oleh koneksi ini sendiri
		false, // No-Wait - false berarti consumer akan menunggu pesan dari server
		nil,   // Arguments - tidak ada argument tambahan
	)
	if err != nil {
		log.Printf("error consuming: %s", err)
		return
	}

	go func() {
		for d := range mesg {
			log.Printf("Received a message: %s", d.Body)
			DataQueue <- d
		}
	}()
}

func (s *Server) Notify() <-chan error {
	return s.error
}

func (s *Server) Shutdown() error {
	select {
	case <-s.error:
		return nil
	default:
	}

	close(s.stop)
	time.Sleep(s.timeout)

	return nil
}

func (s *Server) Declare(ctx context.Context, ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		s.ConsumerExchange,
		"x-delayed-message",
		true,  // durable
		false, // autodelete
		false, // internal
		false, // nowati
		amqp.Table{
			"x-delayed-type": "direct",
		})
	if err != nil {
		log.Printf("failed to declare exchange %v: %v", s.ConsumerExchange, err)

		return err
	}

	// Helper function to declare a queue and bind it to the exchange
	declareAndBindQueue := func(queueName string) error {
		queue, err := ch.QueueDeclare(queueName,
			true,  // durable
			false, // autodelete
			false, // exclusive
			false, // nowait
			nil,   // args
		)
		if err != nil {
			log.Printf("failed to declare queue %v: %v", queueName, err)
			return err
		}

		err = ch.QueueBind(
			queue.Name,
			queue.Name,
			s.ConsumerExchange,
			false,
			nil,
		)
		if err != nil {
			log.Printf("failed to bind queue %v: %v", queueName, err)
			return err
		}

		return nil
	}

	//createTaskQueue := s.cfg.RMQ.Queue + "-" + s.cfg.RMQ.VMName
	createTaskQueue := s.cfg.RMQ.QueueName
	// Declare and bind both queues
	queues := []string{createTaskQueue}
	for _, queueName := range queues {
		if err := declareAndBindQueue(queueName); err != nil {
			return err
		}
	}

	return nil
}

func (s *Server) Consume(ctx context.Context, ch *amqp.Channel) error {
	defer log.Println("consume method finished")

	if err := s.setQoS(ch); err != nil {
		log.Printf("failed to set qos: %v", err)
		return err
	}

	//createTaskQueue := s.cfg.RMQ.Queue + "-" + s.cfg.RMQ.VMName
	createTaskQueue := s.cfg.RMQ.QueueName
	msgs, err := s.consumeChannel(ch, createTaskQueue)
	if err != nil {
		log.Printf("failed to consume channel: %v", err)
		return err
	}

	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				return amqp.ErrClosed
			}

			DataQueue <- msg
		case <-ctx.Done():
			return ctx.Err()
		}
	}

}

func (s *Server) setQoS(ch *amqp.Channel) error {
	return ch.Qos(1, 0, false)
}

func (s *Server) consumeChannel(ch *amqp.Channel, queueName string) (<-chan amqp.Delivery, error) {
	return ch.Consume(
		queueName, // queue
		"",        // Consumer tag - string kosong akan menyebabkan server membuat tag consumer secara otomatis
		false,     // Auto-Acknowledge - secara otomatis mengirimkan acknowledgment setelah menerima pesan
		false,     // Exclusive - false berarti consumer tidak eksklusif untuk queue ini
		false,     // No-Local - false berarti menerima pesan yang dipublish oleh koneksi ini sendiri
		false,     // No-Wait - false berarti consumer akan menunggu pesan dari server
		nil,       // Arguments - tidak ada argument tambahan
	)
}

func setTlsConfig(cfg *config.Config) *tls.Config {
	// Load CA cert jika diperlukan
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true, //#nosec
		MinVersion:         tls.VersionTLS12,
	}

	certFile, err := os.ReadFile(cfg.RMQ.CertPath)
	if err != nil {
		log.Printf("error reading CA cert: %s", err)
		return nil
	}

	cert, err := tls.LoadX509KeyPair(cfg.RMQ.ClientCertPath, cfg.RMQ.ClientKeyPath)
	if err != nil {
		fmt.Println(err)
	}

	caCertPool := x509.NewCertPool()
	if ok := caCertPool.AppendCertsFromPEM(certFile); !ok {
		fmt.Println("Failed to append CA certs.")
	}
	tlsConfig.RootCAs = caCertPool
	tlsConfig.Certificates = []tls.Certificate{cert}

	return tlsConfig
}
