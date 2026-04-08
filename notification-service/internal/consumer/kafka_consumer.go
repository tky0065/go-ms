// Package consumer contains the Kafka consumer loop for the notification-service.
package consumer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/segmentio/kafka-go"

	"github.com/tky0065/go-ms-notification-service/internal/service"
)

// KafkaConsumer reads messages from Kafka topics and routes them to the service layer.
type KafkaConsumer struct {
	reader  *kafka.Reader
	svc     service.NotificationService
}

// NewKafkaConsumer creates a consumer that listens on the given topics.
func NewKafkaConsumer(brokers []string, topics []string, groupID string, svc service.NotificationService) *KafkaConsumer {
	// kafka-go requires one reader per topic, so we use a single reader
	// with a joined topic list via a round-robin group consumer.
	// For simplicity with multiple topics, we create one reader per topic
	// and multiplex them. Here we use the first topic and add the rest via
	// a separate goroutine in Start().
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		GroupTopics:    topics, // multi-topic group consumer
		MinBytes:       1,
		MaxBytes:       10e6, // 10 MB
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})
	return &KafkaConsumer{reader: r, svc: svc}
}

// Start begins consuming messages. It blocks until ctx is cancelled.
func (c *KafkaConsumer) Start(ctx context.Context) error {
	log.Info().Msg("kafka consumer started, waiting for messages...")

	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			// Context cancelled = graceful shutdown
			if ctx.Err() != nil {
				log.Info().Msg("kafka consumer shutting down")
				return nil
			}
			log.Error().Err(err).Msg("kafka fetch error")
			continue
		}

		log.Info().
			Str("topic", msg.Topic).
			Int("partition", msg.Partition).
			Int64("offset", msg.Offset).
			Msg("message received")

		if err := c.processMessage(ctx, msg); err != nil {
			log.Error().Err(err).Str("topic", msg.Topic).Msg("failed to process message")
			// On error we still commit to avoid infinite retry of bad messages.
			// In production, you'd send to a Dead Letter Queue (DLQ) instead.
		}

		// Commit offset after processing (at-least-once semantics)
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Error().Err(err).Msg("kafka commit error")
		}
	}
}

// Close gracefully closes the Kafka reader.
func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}

func (c *KafkaConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var event service.TaskEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		log.Warn().Str("raw", string(msg.Value)).Msg("failed to unmarshal event, skipping")
		return nil // bad message → skip, don't retry
	}

	return c.svc.Handle(ctx, event, string(msg.Value))
}
