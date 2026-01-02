package httpserver

import (
	"context"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/pkg/config"

	"log"
	"net/http"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

const (
	_defaultReadTimeout     = 5 * time.Second
	_defaultWriteTimeout    = 5 * time.Second
	_defaultAddr            = ":80"
	_defaultShutdownTimeout = 5 * time.Second
)

type Server struct {
	server          *http.Server
	notify          chan error
	shutdownTimeout time.Duration
	cfg             *config.Config
}

// New initializes and returns a new Server instance with the provided HTTP handler, configuration, and optional settings.
func New(h http.Handler, cfg *config.Config, opts ...Options) *Server {
	h2s := &http2.Server{
		MaxConcurrentStreams: 250,
		MaxReadFrameSize:     1048576,
		IdleTimeout:          10 * time.Second,
	}
	handler := h2c.NewHandler(h, h2s)

	s := &Server{
		server: &http.Server{
			Handler:      handler,
			ReadTimeout:  _defaultReadTimeout,
			WriteTimeout: _defaultWriteTimeout,
			Addr:         _defaultAddr,
		},
		notify:          make(chan error, 1),
		shutdownTimeout: _defaultShutdownTimeout,
		cfg:             cfg,
	}

	for _, opt := range opts {
		opt(s)
	}

	s.Start()

	return s
}

// Start initiates the server to begin listening for incoming HTTP requests, optionally using SSL if configured.
func (s *Server) Start() {
	go func() {
		if s.cfg.HttpServer.UseSSL {
			cert := fmt.Sprintf("%s%s", s.cfg.App.BaseDir, s.cfg.HttpServer.SSLCert)
			key := fmt.Sprintf("%s%s", s.cfg.App.BaseDir, s.cfg.HttpServer.SSLKey)
			log.Printf("Server run use tls is listening on %s \n", s.server.Addr)
			s.notify <- s.server.ListenAndServeTLS(cert, key)
		} else {
			log.Printf("Server is listening on %s \n", s.server.Addr)
			s.notify <- s.server.ListenAndServe()
		}
		close(s.notify)
	}()
}

func (s *Server) Notify() <-chan error {
	return s.notify
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}

	log.Println("server exiting")

	select {
	case <-ctx.Done():
		log.Println("server shutdown of ", s.shutdownTimeout, " timeout")
	}

	return nil
}

//
//func (s *Server) GracefulShutdown() error {
//	wait, ctx := grace.NewWait()
//	err := wait.WaitWithTimeoutAndFunc(s.shutdownTimeout, func() error {
//		ticker := time.NewTicker(2 * time.Second)
//		for {
//			select {
//			case <-ticker.C:
//				log.Printf("ticker 2s ticked\n")
//				// testcase what happens if an error occured
//				// return fmt.Errorf("test error ticker 2s")
//			case <-ctx.Done():
//				log.Printf("closing ticker 2s goroutine\n")
//				return nil
//			}
//		}
//	})
//	fmt.Println("have error: ", err, "")
//	if err != nil {
//		log.Println("finished clean")
//		return err
//	} else {
//		log.Printf("received error: %v", err)
//		return nil
//	}
//}
