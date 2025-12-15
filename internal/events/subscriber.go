// Package events - Event Subscriber
//
// Chapter 18: Event-Driven Architecture
// =====================================
// Durable event subscription with RabbitMQ

package events

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Subscriber subscribes to events from RabbitMQ
type Subscriber struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	handlers map[string]Handler
	logger   *slog.Logger
	mu       sync.RWMutex
	done     chan struct{}
}

// SubscriberConfig holds subscriber configuration
type SubscriberConfig struct {
	URL      string
	Exchange string
	Queue    string
	Logger   *slog.Logger
}

// NewSubscriber creates a new event subscriber
func NewSubscriber(cfg *SubscriberConfig) (*Subscriber, error) {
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
		cfg.Exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue
	_, err = ch.QueueDeclare(
		cfg.Queue,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	return &Subscriber{
		conn:     conn,
		channel:  ch,
		handlers: make(map[string]Handler),
		logger:   cfg.Logger,
		done:     make(chan struct{}),
	}, nil
}

// Close closes the subscriber
func (s *Subscriber) Close() error {
	close(s.done)
	if err := s.channel.Close(); err != nil {
		return err
	}
	return s.conn.Close()
}

// Subscribe registers a handler for an event type
func (s *Subscriber) Subscribe(exchange, queue, eventType string, handler Handler) error {
	// Bind queue to exchange with routing key
	err := s.channel.QueueBind(
		queue,
		eventType, // routing key pattern (supports wildcards)
		exchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	s.mu.Lock()
	s.handlers[eventType] = handler
	s.mu.Unlock()

	s.logger.Info("Subscribed to event",
		"event_type", eventType,
		"queue", queue,
	)

	return nil
}

// Start starts consuming messages
func (s *Subscriber) Start(ctx context.Context, queue string, concurrency int) error {
	// Set prefetch count for fair dispatch
	if err := s.channel.Qos(concurrency, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := s.channel.Consume(
		queue,
		"",    // consumer tag
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	s.logger.Info("Started consuming events",
		"queue", queue,
		"concurrency", concurrency,
	)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			s.worker(ctx, msgs, workerID)
		}(i)
	}

	// Wait for shutdown
	<-s.done
	wg.Wait()

	return nil
}

// worker processes messages
func (s *Subscriber) worker(ctx context.Context, msgs <-chan amqp.Delivery, workerID int) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.done:
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			s.handleMessage(ctx, msg, workerID)
		}
	}
}

// handleMessage handles a single message
func (s *Subscriber) handleMessage(ctx context.Context, msg amqp.Delivery, workerID int) {
	event, err := FromJSON(msg.Body)
	if err != nil {
		s.logger.Error("Failed to parse event",
			"error", err,
			"worker_id", workerID,
		)
		msg.Nack(false, false) // Reject without requeue
		return
	}

	s.logger.Info("Processing event",
		"event_id", event.ID,
		"event_type", event.Type,
		"worker_id", workerID,
	)

	// Find handler
	s.mu.RLock()
	handler, ok := s.handlers[event.Type]
	if !ok {
		// Try wildcard handler
		handler, ok = s.handlers["*"]
	}
	s.mu.RUnlock()

	if !ok {
		s.logger.Warn("No handler for event type",
			"event_type", event.Type,
		)
		msg.Ack(false)
		return
	}

	// Execute handler
	if err := handler(ctx, event); err != nil {
		s.logger.Error("Handler failed",
			"event_id", event.ID,
			"event_type", event.Type,
			"error", err,
			"worker_id", workerID,
		)
		// Requeue for retry
		msg.Nack(false, true)
		return
	}

	msg.Ack(false)
	s.logger.Info("Event processed",
		"event_id", event.ID,
		"event_type", event.Type,
		"worker_id", workerID,
	)
}

// ============================================================
// DEAD LETTER HANDLING
// ============================================================

// SetupDeadLetterQueue sets up dead letter handling
func (s *Subscriber) SetupDeadLetterQueue(mainQueue, dlxExchange, dlQueue string) error {
	// Declare dead letter exchange
	err := s.channel.ExchangeDeclare(
		dlxExchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare DLX exchange: %w", err)
	}

	// Declare dead letter queue
	_, err = s.channel.QueueDeclare(
		dlQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare DL queue: %w", err)
	}

	// Bind DL queue to DLX
	err = s.channel.QueueBind(
		dlQueue,
		mainQueue, // routing key = original queue name
		dlxExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind DL queue: %w", err)
	}

	return nil
}

