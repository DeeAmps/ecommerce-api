// Package events - Event Publisher
//
// Chapter 18: Event-Driven Architecture
// =====================================
// Durable event publishing with RabbitMQ

package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publisher publishes events to RabbitMQ
type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	logger  *slog.Logger
}

// PublisherConfig holds publisher configuration
type PublisherConfig struct {
	URL      string
	Exchange string
	Logger   *slog.Logger
}

// NewPublisher creates a new event publisher
func NewPublisher(cfg *PublisherConfig) (*Publisher, error) {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		cfg.Exchange, // name
		"topic",      // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	return &Publisher{
		conn:    conn,
		channel: ch,
		logger:  cfg.Logger,
	}, nil
}

// Close closes the publisher
func (p *Publisher) Close() error {
	if err := p.channel.Close(); err != nil {
		return err
	}
	return p.conn.Close()
}

// Publish publishes an event
func (p *Publisher) Publish(ctx context.Context, exchange string, event *Event) error {
	body, err := event.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize event: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = p.channel.PublishWithContext(
		ctx,
		exchange,    // exchange
		event.Type,  // routing key (event type)
		false,       // mandatory
		false,       // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    event.OccurredAt,
			MessageId:    event.ID,
			Body:         body,
			Headers: amqp.Table{
				"event_type":    event.Type,
				"aggregate_id":  event.AggregateID,
				"version":       event.Version,
			},
		},
	)

	if err != nil {
		p.logger.Error("Failed to publish event",
			"event_id", event.ID,
			"event_type", event.Type,
			"error", err,
		)
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.Info("Event published",
		"event_id", event.ID,
		"event_type", event.Type,
		"aggregate_id", event.AggregateID,
	)

	return nil
}

// PublishBatch publishes multiple events
func (p *Publisher) PublishBatch(ctx context.Context, exchange string, events []*Event) error {
	for _, event := range events {
		if err := p.Publish(ctx, exchange, event); err != nil {
			return err
		}
	}
	return nil
}

// ============================================================
// OUTBOX PATTERN
// ============================================================

// OutboxEvent represents an event in the outbox table
type OutboxEvent struct {
	ID          string    `json:"id"`
	EventType   string    `json:"event_type"`
	AggregateID string    `json:"aggregate_id"`
	Payload     []byte    `json:"payload"`
	CreatedAt   time.Time `json:"created_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	Attempts    int       `json:"attempts"`
	LastError   string    `json:"last_error,omitempty"`
}

// OutboxPublisher publishes events from the outbox table
// This ensures events are only published after the transaction commits
type OutboxPublisher struct {
	publisher *Publisher
	logger    *slog.Logger
}

// NewOutboxPublisher creates a new outbox publisher
func NewOutboxPublisher(publisher *Publisher, logger *slog.Logger) *OutboxPublisher {
	return &OutboxPublisher{
		publisher: publisher,
		logger:    logger,
	}
}

// ProcessOutbox processes unpublished events from the outbox
func (op *OutboxPublisher) ProcessOutbox(ctx context.Context, events []*OutboxEvent, exchange string) error {
	for _, outboxEvent := range events {
		event, err := FromJSON(outboxEvent.Payload)
		if err != nil {
			op.logger.Error("Failed to deserialize outbox event",
				"event_id", outboxEvent.ID,
				"error", err,
			)
			continue
		}

		if err := op.publisher.Publish(ctx, exchange, event); err != nil {
			op.logger.Error("Failed to publish outbox event",
				"event_id", outboxEvent.ID,
				"error", err,
			)
			continue
		}
	}

	return nil
}

// ============================================================
// EVENT STORE
// ============================================================

// EventStore stores events for event sourcing
type EventStore interface {
	// Append appends events to a stream
	Append(ctx context.Context, streamID string, events []*Event, expectedVersion int) error

	// Load loads all events for a stream
	Load(ctx context.Context, streamID string) ([]*Event, error)

	// LoadFromVersion loads events from a specific version
	LoadFromVersion(ctx context.Context, streamID string, fromVersion int) ([]*Event, error)
}

// StoredEvent represents an event in the event store
type StoredEvent struct {
	ID          string          `json:"id"`
	StreamID    string          `json:"stream_id"`
	Type        string          `json:"type"`
	Data        json.RawMessage `json:"data"`
	Metadata    json.RawMessage `json:"metadata"`
	Version     int             `json:"version"`
	OccurredAt  time.Time       `json:"occurred_at"`
}

