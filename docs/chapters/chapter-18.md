# Chapter 18: Event-Driven Architecture

> **Branch:** `chapter-18-event-driven`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Implement event bus pattern
- Set up RabbitMQ for durable messaging
- Create event handlers
- Implement saga pattern for distributed transactions

---

## 📚 Prerequisites

- Completed Chapters 1-17
- RabbitMQ running (via Docker)
- Understanding of messaging patterns

---

## 📨 Event-Driven Overview

### Why Events?

| Synchronous | Event-Driven |
|-------------|--------------|
| Tight coupling | Loose coupling |
| Blocking calls | Non-blocking |
| Single failure point | Resilient |
| Hard to scale | Easy to scale |

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Event Flow                                │
│                                                              │
│  ┌──────────┐    Publish     ┌──────────────┐              │
│  │ Service  │ ───────────────► │   RabbitMQ   │              │
│  │    A     │                 │   Exchange   │              │
│  └──────────┘                 └──────┬───────┘              │
│                                      │                      │
│                    ┌─────────────────┼─────────────────┐   │
│                    │                 │                  │   │
│                    ▼                 ▼                  ▼   │
│              ┌──────────┐     ┌──────────┐      ┌──────────┐│
│              │ Queue A  │     │ Queue B  │      │ Queue C  ││
│              └────┬─────┘     └────┬─────┘      └────┬─────┘│
│                   │                │                  │     │
│                   ▼                ▼                  ▼     │
│              ┌──────────┐    ┌──────────┐      ┌──────────┐ │
│              │Service B │    │Service C │      │Service D │ │
│              └──────────┘    └──────────┘      └──────────┘ │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Event Bus

### In-Memory Event Bus

```go
type EventBus struct {
    handlers map[string][]Handler
    mu       sync.RWMutex
}

func (eb *EventBus) Subscribe(eventType string, handler Handler) {
    eb.mu.Lock()
    defer eb.mu.Unlock()
    eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

func (eb *EventBus) Publish(ctx context.Context, event *Event) error {
    eb.mu.RLock()
    handlers := eb.handlers[event.Type]
    eb.mu.RUnlock()

    for _, handler := range handlers {
        if err := handler(ctx, event); err != nil {
            // Log error but continue with other handlers
            log.Error("Handler failed", "error", err)
        }
    }
    return nil
}
```

### Event Structure

```go
type Event struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    AggregateID string                 `json:"aggregate_id"`
    Payload     map[string]interface{} `json:"payload"`
    Metadata    map[string]string      `json:"metadata"`
    OccurredAt  time.Time              `json:"occurred_at"`
}

func NewEvent(eventType, aggregateID string, payload map[string]interface{}) *Event {
    return &Event{
        ID:          uuid.New().String(),
        Type:        eventType,
        AggregateID: aggregateID,
        Payload:     payload,
        OccurredAt:  time.Now(),
    }
}
```

---

## 📖 RabbitMQ Publisher

### Publisher Setup

```go
func NewPublisher(cfg *PublisherConfig) (*Publisher, error) {
    conn, _ := amqp.Dial(cfg.URL)
    ch, _ := conn.Channel()
    
    // Declare exchange
    ch.ExchangeDeclare(
        cfg.Exchange,
        "topic",  // type
        true,     // durable
        false,    // auto-deleted
        false,    // internal
        false,    // no-wait
        nil,
    )
    
    return &Publisher{conn: conn, channel: ch}, nil
}
```

### Publishing Events

```go
func (p *Publisher) Publish(ctx context.Context, exchange string, event *Event) error {
    body, _ := event.ToJSON()
    
    return p.channel.PublishWithContext(
        ctx,
        exchange,
        event.Type,  // routing key
        false,
        false,
        amqp.Publishing{
            ContentType:  "application/json",
            DeliveryMode: amqp.Persistent,
            MessageId:    event.ID,
            Body:         body,
        },
    )
}
```

---

## 📖 RabbitMQ Subscriber

### Consumer Setup

```go
func (s *Subscriber) Start(ctx context.Context, queue string, concurrency int) error {
    s.channel.Qos(concurrency, 0, false)  // Prefetch
    
    msgs, _ := s.channel.Consume(
        queue,
        "",     // consumer tag
        false,  // auto-ack
        false,  // exclusive
        false,  // no-local
        false,  // no-wait
        nil,
    )
    
    // Start worker pool
    for i := 0; i < concurrency; i++ {
        go s.worker(ctx, msgs, i)
    }
    
    return nil
}
```

### Message Handling

```go
func (s *Subscriber) handleMessage(ctx context.Context, msg amqp.Delivery) {
    event, err := FromJSON(msg.Body)
    if err != nil {
        msg.Nack(false, false)  // Reject without requeue
        return
    }
    
    handler := s.handlers[event.Type]
    if handler == nil {
        msg.Ack(false)
        return
    }
    
    if err := handler(ctx, event); err != nil {
        msg.Nack(false, true)  // Requeue for retry
        return
    }
    
    msg.Ack(false)
}
```

---

## 📖 Saga Pattern

### What is a Saga?

A saga manages distributed transactions by:
1. Executing steps in sequence
2. Compensating on failure
3. Maintaining consistency across services

### Order Saga Example

```
┌─────────────────────────────────────────────────────────────┐
│                    Order Saga Flow                           │
│                                                              │
│  1. Reserve Inventory ─────► Success ─────► Continue        │
│                        │                                    │
│                        └─► Failure ─────► STOP              │
│                                                              │
│  2. Charge Payment ────────► Success ─────► Continue        │
│                        │                                    │
│                        └─► Failure ─────► Release Inventory │
│                                                              │
│  3. Confirm Order ─────────► Success ─────► Continue        │
│                        │                                    │
│                        └─► Failure ─────► Refund + Release  │
│                                                              │
│  4. Send Notification ─────► Done                           │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Saga Implementation

```go
type Saga struct {
    Steps []*Step
}

type Step struct {
    Name       string
    Execute    func(ctx context.Context, data interface{}) error
    Compensate func(ctx context.Context, data interface{}) error
}

func (s *Saga) Execute(ctx context.Context, data interface{}) error {
    for i, step := range s.Steps {
        if err := step.Execute(ctx, data); err != nil {
            // Compensate executed steps in reverse
            s.compensate(ctx, i-1, data)
            return err
        }
    }
    return nil
}

func (s *Saga) compensate(ctx context.Context, fromStep int, data interface{}) {
    for i := fromStep; i >= 0; i-- {
        step := s.Steps[i]
        if step.Compensate != nil {
            step.Compensate(ctx, data)
        }
    }
}
```

---

## 🎯 Best Practices

### 1. Idempotent Handlers
```go
func handleOrderCreated(ctx context.Context, event *Event) error {
    // Check if already processed
    if processed, _ := store.IsProcessed(event.ID); processed {
        return nil
    }
    
    // Process event
    // ...
    
    // Mark as processed
    store.MarkProcessed(event.ID)
    return nil
}
```

### 2. Dead Letter Queues
```go
// Setup DLQ for failed messages
ch.QueueDeclare("events.dead_letter", true, false, false, false, nil)
```

### 3. Correlation IDs
```go
event.WithCorrelationID(requestID)
event.WithCausationID(parentEventID)
```

### 4. Event Versioning
```go
type Event struct {
    Version int `json:"version"`
    // ...
}
```

---

## 📝 Exercises

1. **Add event sourcing** - Store all events for replay

2. **Implement CQRS** - Separate read/write models

3. **Create order saga** - Full implementation

4. **Add event replay** - Rebuild state from events

---

## 🔜 Next Chapter

In **Chapter 19: API Gateway Pattern**, we'll:
- Create an API gateway
- Implement request routing
- Add request transformation
- Handle service aggregation

---

## 📚 Additional Resources

- [RabbitMQ Tutorials](https://www.rabbitmq.com/getstarted.html)
- [Saga Pattern](https://microservices.io/patterns/data/saga.html)
- [Event Sourcing](https://martinfowler.com/eaaDev/EventSourcing.html)

