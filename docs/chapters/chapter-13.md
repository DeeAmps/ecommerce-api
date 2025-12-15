# Chapter 13: Background Jobs

> **Branch:** `chapter-13-background-jobs`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Set up a job queue with Redis
- Create worker processes
- Handle async tasks (emails, notifications)
- Implement job retries and dead letter queues
- Schedule delayed jobs

---

## 📚 Prerequisites

- Completed Chapters 1-12
- Redis running locally
- Understanding of async processing

---

## 📋 Background Jobs Overview

### Why Background Jobs?

| Sync Processing | Async Processing |
|-----------------|------------------|
| Blocks HTTP response | Returns immediately |
| User waits | Better UX |
| Can timeout | Handles long tasks |
| No retries | Built-in retries |

### Use Cases

- Sending emails
- Processing payments
- Generating reports
- Syncing search index
- Cleanup tasks
- Sending notifications

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Job Processing Flow                       │
│                                                              │
│  ┌──────────┐    Enqueue     ┌──────────┐                  │
│  │ HTTP     │ ───────────────► │  Redis   │                  │
│  │ Handler  │                 │  Queue   │                  │
│  └──────────┘                 └────┬─────┘                  │
│                                    │                         │
│       ┌────────────────────────────┼───────────────────┐    │
│       │                            │                    │    │
│       ▼                            ▼                    ▼    │
│  ┌─────────┐              ┌─────────┐              ┌─────────┐│
│  │Worker 1 │              │Worker 2 │              │Worker 3 ││
│  └────┬────┘              └────┬────┘              └────┬────┘│
│       │                        │                        │    │
│       ▼                        ▼                        ▼    │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │                    Job Handlers                          │ │
│  │  • Send Email    • Sync Search    • Process Order       │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Implementation

### Job Structure

```go
type Job struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    Payload     map[string]interface{} `json:"payload"`
    Attempts    int                    `json:"attempts"`
    MaxAttempts int                    `json:"max_attempts"`
    CreatedAt   time.Time              `json:"created_at"`
    ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
    Error       string                 `json:"error,omitempty"`
}
```

### Enqueueing Jobs

```go
// Enqueue with options
job, err := queue.Enqueue(ctx, "send_email", map[string]interface{}{
    "to":       "user@example.com",
    "subject":  "Order Confirmation",
    "template": "order_confirmation",
}, &EnqueueOptions{
    Priority:    PriorityHigh,
    MaxAttempts: 3,
})

// Convenience methods
queue.SendEmail(ctx, to, subject, template, data)
queue.SendOrderConfirmation(ctx, orderID, userEmail)
queue.SyncProductToSearch(ctx, productID)
```

### Worker Processing

```go
func (w *Worker) process(ctx context.Context, workerID int) {
    queueKeys := []string{"jobs:high", "jobs:default", "jobs:low"}
    
    for {
        // Block waiting for a job
        result, err := w.redis.BLPop(ctx, 5*time.Second, queueKeys...).Result()
        if err != nil {
            continue
        }

        var job Job
        json.Unmarshal([]byte(result[1]), &job)

        // Find and execute handler
        handler := w.handlers[job.Type]
        err = handler(ctx, &job)

        if err != nil {
            job.Attempts++
            if job.Attempts >= job.MaxAttempts {
                w.moveToDeadLetter(ctx, &job, err.Error())
            } else {
                w.scheduleRetry(ctx, &job)
            }
        }
    }
}
```

### Job Handlers

```go
func (h *Handlers) HandleSendEmail(ctx context.Context, job *Job) error {
    to := job.Payload["to"].(string)
    subject := job.Payload["subject"].(string)
    template := job.Payload["template"].(string)
    data := job.Payload["data"].(map[string]interface{})

    return h.emailService.SendEmail(ctx, to, subject, template, data)
}
```

---

## 📖 Priority Queues

```go
const (
    PriorityHigh    = "high"     // Payment confirmations
    PriorityDefault = "default"  // Regular tasks
    PriorityLow     = "low"      // Reports, cleanup
)

// Workers process high priority first
queueKeys := []string{"jobs:high", "jobs:default", "jobs:low"}
```

---

## 📖 Delayed Jobs

```go
// Schedule for later
queue.EnqueueAt(ctx, "send_reminder", payload, time.Now().Add(24*time.Hour))

// Or with delay
queue.Enqueue(ctx, "send_email", payload, &EnqueueOptions{
    Delay: 30 * time.Minute,
})

// Delayed job processor
func (w *Worker) processDelayedJobs(ctx context.Context) {
    now := float64(time.Now().Unix())
    
    // Get due jobs from sorted set
    jobs, _ := w.redis.ZRangeByScore(ctx, "jobs:delayed", &redis.ZRangeBy{
        Min: "-inf",
        Max: fmt.Sprintf("%f", now),
    }).Result()

    for _, jobData := range jobs {
        // Move to processing queue
        w.redis.ZRem(ctx, "jobs:delayed", jobData)
        w.redis.RPush(ctx, "jobs:default", jobData)
    }
}
```

---

## 📖 Error Handling & Retries

```go
// Exponential backoff
func (w *Worker) scheduleRetry(ctx context.Context, job *Job) {
    // 1s, 2s, 4s, 8s, 16s...
    delay := time.Duration(1<<uint(job.Attempts-1)) * time.Second
    if delay > 5*time.Minute {
        delay = 5 * time.Minute
    }

    scheduledAt := time.Now().Add(delay)
    job.ScheduledAt = &scheduledAt
    
    data, _ := json.Marshal(job)
    w.redis.ZAdd(ctx, "jobs:delayed", redis.Z{
        Score:  float64(scheduledAt.Unix()),
        Member: data,
    })
}

// Dead letter queue
func (w *Worker) moveToDeadLetter(ctx context.Context, job *Job, reason string) {
    job.Error = reason
    data, _ := json.Marshal(job)
    w.redis.RPush(ctx, "jobs:dead_letter", data)
}
```

---

## 📖 Running Workers

```go
func main() {
    // Create worker
    worker := jobs.NewWorker(redisClient, &jobs.WorkerConfig{
        Queues:      []string{"high", "default", "low"},
        Concurrency: 5,
    })

    // Register handlers
    handlers := jobs.NewHandlers(&jobs.HandlersConfig{
        Logger:       logger,
        EmailService: emailService,
    })
    handlers.RegisterAll(worker)

    // Start worker
    ctx := context.Background()
    worker.Start(ctx)
    worker.StartDelayedProcessor(ctx)

    // Graceful shutdown
    <-shutdown
    worker.Stop()
}
```

---

## 🎯 Best Practices

### 1. Idempotent Jobs
```go
// Jobs may run multiple times - make them safe
func (h *Handlers) HandleSendEmail(ctx context.Context, job *Job) error {
    // Check if email already sent
    if h.emailRepo.WasSent(ctx, job.ID) {
        return nil // Already processed
    }
    // Send and mark as sent
}
```

### 2. Small Payloads
```go
// Good: Store ID, fetch details in handler
payload := map[string]interface{}{
    "order_id": orderID,
}

// Bad: Store entire order object
payload := map[string]interface{}{
    "order": largeOrderObject,
}
```

### 3. Timeouts
```go
jobCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
defer cancel()
err := handler(jobCtx, job)
```

### 4. Monitor Dead Letter Queue
```go
stats, _ := queue.GetStats(ctx)
if stats.DeadLetter > 100 {
    alertAdmin("High dead letter count!")
}
```

---

## 📝 Exercises

1. **Add job metrics** - Track processing time, success rate

2. **Implement job cancellation** - Cancel pending jobs

3. **Create job dashboard** - View queue status

4. **Add webhook jobs** - Notify external systems

---

## 🔜 Next Chapter

In **Chapter 14: Logging & Monitoring**, we'll:
- Set up structured logging with slog
- Implement distributed tracing with Jaeger
- Create health check endpoints
- Add Prometheus metrics

---

## 📚 Additional Resources

- [Redis Queues](https://redis.io/docs/data-types/lists/)
- [Background Jobs Best Practices](https://blog.logrocket.com/background-jobs-golang/)
- [Exponential Backoff](https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/)

