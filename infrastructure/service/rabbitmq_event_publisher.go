package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/domain/service"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/elsyarif/boilerplate-gin/pkg/logger"
	"github.com/elsyarif/boilerplate-gin/pkg/rmqp"
)

type RabbitMQEventPublisher struct {
	cfg        *config.Config
	log        logger.Logger
	amqpServer rmqp.ServerRabbitMQ
}

func NewRabbitMQEventPublisher(cfg *config.Config, log logger.Logger, amqpServer rmqp.ServerRabbitMQ) service.EventPublisher {
	return &RabbitMQEventPublisher{
		cfg:        cfg,
		log:        log,
		amqpServer: amqpServer,
	}
}

func (i *RabbitMQEventPublisher) Publish(ctx context.Context, queueName string, event interface{}, correlationId string, header *map[string]interface{}) error {
	bytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = i.amqpServer.PublishWithDelayHeader(ctx, queueName, "application/json", []byte(string(bytes)), correlationId, header)
	if err != nil {
		return err
	}

	fmt.Println("RabbitMQEventPublisher Publish", string(bytes))

	return nil
}

func (i *RabbitMQEventPublisher) Republish(ctx context.Context, routingKey string, event interface{}, correlationId string, header *map[string]interface{}) error {
	fmt.Println("RabbitMQEventPublisher Republish")
	return nil
}
