// Package jobs - Job Queue
//
// Chapter 13: Background Jobs
// ===========================
// Job queue for enqueueing tasks

package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Queue priorities
const (
	PriorityHigh    = "high"
	PriorityDefault = "default"
	PriorityLow     = "low"
)

// Job types
const (
	JobTypeSendEmail         = "send_email"
	JobTypeSendSMS           = "send_sms"
	JobTypeProcessOrder      = "process_order"
	JobTypeSyncSearch        = "sync_search"
	JobTypeGenerateReport    = "generate_report"
	JobTypeCleanupExpired    = "cleanup_expired"
	JobTypeSendNotification  = "send_notification"
	JobTypeProcessRefund     = "process_refund"
	JobTypeUpdateInventory   = "update_inventory"
	JobTypeExportData        = "export_data"
)

// Queue manages the job queue
type Queue struct {
	redis *redis.Client
}

// NewQueue creates a new job queue
func NewQueue(redisClient *redis.Client) *Queue {
	return &Queue{redis: redisClient}
}

// EnqueueOptions holds options for enqueueing a job
type EnqueueOptions struct {
	Priority    string
	Delay       time.Duration
	MaxAttempts int
}

// DefaultEnqueueOptions returns default enqueue options
func DefaultEnqueueOptions() *EnqueueOptions {
	return &EnqueueOptions{
		Priority:    PriorityDefault,
		Delay:       0,
		MaxAttempts: 3,
	}
}

// Enqueue adds a job to the queue
func (q *Queue) Enqueue(ctx context.Context, jobType string, payload map[string]interface{}, opts *EnqueueOptions) (*Job, error) {
	if opts == nil {
		opts = DefaultEnqueueOptions()
	}

	job := &Job{
		ID:          uuid.New().String(),
		Type:        jobType,
		Payload:     payload,
		Attempts:    0,
		MaxAttempts: opts.MaxAttempts,
		CreatedAt:   time.Now(),
	}

	data, err := json.Marshal(job)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal job: %w", err)
	}

	// If delayed, add to sorted set
	if opts.Delay > 0 {
		scheduledAt := time.Now().Add(opts.Delay)
		job.ScheduledAt = &scheduledAt
		
		err = q.redis.ZAdd(ctx, "jobs:delayed", redis.Z{
			Score:  float64(scheduledAt.Unix()),
			Member: data,
		}).Err()
	} else {
		// Add to priority queue
		queueKey := "jobs:" + opts.Priority
		err = q.redis.RPush(ctx, queueKey, data).Err()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to enqueue job: %w", err)
	}

	return job, nil
}

// EnqueueAt schedules a job for a specific time
func (q *Queue) EnqueueAt(ctx context.Context, jobType string, payload map[string]interface{}, at time.Time) (*Job, error) {
	delay := time.Until(at)
	if delay < 0 {
		delay = 0
	}

	return q.Enqueue(ctx, jobType, payload, &EnqueueOptions{
		Priority:    PriorityDefault,
		Delay:       delay,
		MaxAttempts: 3,
	})
}

// ============================================================
// CONVENIENCE METHODS
// ============================================================

// SendEmail enqueues an email job
func (q *Queue) SendEmail(ctx context.Context, to, subject, template string, data map[string]interface{}) (*Job, error) {
	return q.Enqueue(ctx, JobTypeSendEmail, map[string]interface{}{
		"to":       to,
		"subject":  subject,
		"template": template,
		"data":     data,
	}, &EnqueueOptions{Priority: PriorityHigh, MaxAttempts: 3})
}

// SendOrderConfirmation enqueues an order confirmation email
func (q *Queue) SendOrderConfirmation(ctx context.Context, orderID, userEmail string) (*Job, error) {
	return q.SendEmail(ctx, userEmail, "Order Confirmation", "order_confirmation", map[string]interface{}{
		"order_id": orderID,
	})
}

// SendShippingNotification enqueues a shipping notification
func (q *Queue) SendShippingNotification(ctx context.Context, orderID, userEmail, trackingNumber string) (*Job, error) {
	return q.SendEmail(ctx, userEmail, "Your Order Has Shipped!", "shipping_notification", map[string]interface{}{
		"order_id":        orderID,
		"tracking_number": trackingNumber,
	})
}

// SyncProductToSearch enqueues a search sync job
func (q *Queue) SyncProductToSearch(ctx context.Context, productID string) (*Job, error) {
	return q.Enqueue(ctx, JobTypeSyncSearch, map[string]interface{}{
		"product_id": productID,
		"action":     "index",
	}, &EnqueueOptions{Priority: PriorityLow, MaxAttempts: 5})
}

// RemoveProductFromSearch enqueues a search removal job
func (q *Queue) RemoveProductFromSearch(ctx context.Context, productID string) (*Job, error) {
	return q.Enqueue(ctx, JobTypeSyncSearch, map[string]interface{}{
		"product_id": productID,
		"action":     "delete",
	}, &EnqueueOptions{Priority: PriorityLow, MaxAttempts: 5})
}

// ProcessOrder enqueues an order processing job
func (q *Queue) ProcessOrder(ctx context.Context, orderID string) (*Job, error) {
	return q.Enqueue(ctx, JobTypeProcessOrder, map[string]interface{}{
		"order_id": orderID,
	}, &EnqueueOptions{Priority: PriorityHigh, MaxAttempts: 3})
}

// GenerateReport enqueues a report generation job
func (q *Queue) GenerateReport(ctx context.Context, reportType string, params map[string]interface{}) (*Job, error) {
	payload := map[string]interface{}{
		"report_type": reportType,
		"params":      params,
	}
	return q.Enqueue(ctx, JobTypeGenerateReport, payload, &EnqueueOptions{
		Priority:    PriorityLow,
		MaxAttempts: 2,
	})
}

// CleanupExpiredData enqueues a cleanup job
func (q *Queue) CleanupExpiredData(ctx context.Context, dataType string) (*Job, error) {
	return q.Enqueue(ctx, JobTypeCleanupExpired, map[string]interface{}{
		"data_type": dataType,
	}, &EnqueueOptions{Priority: PriorityLow, MaxAttempts: 1})
}

// ============================================================
// QUEUE STATS
// ============================================================

// QueueStats represents queue statistics
type QueueStats struct {
	HighPriority    int64 `json:"high_priority"`
	DefaultPriority int64 `json:"default_priority"`
	LowPriority     int64 `json:"low_priority"`
	Delayed         int64 `json:"delayed"`
	DeadLetter      int64 `json:"dead_letter"`
}

// GetStats returns queue statistics
func (q *Queue) GetStats(ctx context.Context) (*QueueStats, error) {
	high, _ := q.redis.LLen(ctx, "jobs:high").Result()
	def, _ := q.redis.LLen(ctx, "jobs:default").Result()
	low, _ := q.redis.LLen(ctx, "jobs:low").Result()
	delayed, _ := q.redis.ZCard(ctx, "jobs:delayed").Result()
	dead, _ := q.redis.LLen(ctx, "jobs:dead_letter").Result()

	return &QueueStats{
		HighPriority:    high,
		DefaultPriority: def,
		LowPriority:     low,
		Delayed:         delayed,
		DeadLetter:      dead,
	}, nil
}

// GetDeadLetterJobs retrieves jobs from the dead letter queue
func (q *Queue) GetDeadLetterJobs(ctx context.Context, limit int64) ([]*Job, error) {
	results, err := q.redis.LRange(ctx, "jobs:dead_letter", 0, limit-1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get dead letter jobs: %w", err)
	}

	jobs := make([]*Job, 0, len(results))
	for _, data := range results {
		var job Job
		if err := json.Unmarshal([]byte(data), &job); err != nil {
			continue
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// RetryDeadLetterJob moves a job from dead letter back to the queue
func (q *Queue) RetryDeadLetterJob(ctx context.Context, jobID string) error {
	// Find and remove the job from dead letter
	results, err := q.redis.LRange(ctx, "jobs:dead_letter", 0, -1).Result()
	if err != nil {
		return fmt.Errorf("failed to get dead letter jobs: %w", err)
	}

	for _, data := range results {
		var job Job
		if err := json.Unmarshal([]byte(data), &job); err != nil {
			continue
		}
		
		if job.ID == jobID {
			// Remove from dead letter
			q.redis.LRem(ctx, "jobs:dead_letter", 1, data)
			
			// Reset attempts and re-queue
			job.Attempts = 0
			job.Error = ""
			newData, _ := json.Marshal(&job)
			q.redis.RPush(ctx, "jobs:default", newData)
			
			return nil
		}
	}

	return fmt.Errorf("job not found in dead letter queue")
}

// ClearDeadLetterQueue clears all jobs from the dead letter queue
func (q *Queue) ClearDeadLetterQueue(ctx context.Context) error {
	return q.redis.Del(ctx, "jobs:dead_letter").Err()
}

