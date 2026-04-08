// Package kafka provides a Kafka event publisher for the task-service.
package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

// EventPublisher defines the contract for publishing domain events.
type EventPublisher interface {
	Publish(ctx context.Context, topic string, event any) error
	Close() error
}

// TaskEvent is the payload sent on Kafka topics.
type TaskEvent struct {
	TaskID    string `json:"task_id"`
	ProjectID string `json:"project_id"`
	Status    string `json:"status"`
	EventType string `json:"event_type"` // "task.created" | "task.updated"
	OccuredAt string `json:"occured_at"`
}

type publisher struct {
	writer *kafka.Writer
}

// NewPublisher creates a new Kafka publisher.
// brokers is a comma-separated list of broker addresses.
func NewPublisher(brokers []string) EventPublisher {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		// RequiredAcks ensures the leader acknowledges the write
		RequiredAcks: kafka.RequireOne,
		// Auto-create topics if they don't exist
		AllowAutoTopicCreation: true,
	}
	return &publisher{writer: w}
}

// Publish serializes the event as JSON and sends it to the given topic.
func (p *publisher) Publish(ctx context.Context, topic string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Value: payload,
	})
}

// Close flushes and closes the underlying Kafka writer.
func (p *publisher) Close() error {
	return p.writer.Close()
}
