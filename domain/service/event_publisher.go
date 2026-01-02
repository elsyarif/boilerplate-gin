package service

import "context"

type EventPublisher interface {
	Publish(ctx context.Context, queueName string, event interface{}, correlationId string, header *map[string]interface{}) error
	Republish(ctx context.Context, queueName string, event interface{}, correlationId string, header *map[string]interface{}) error
}
