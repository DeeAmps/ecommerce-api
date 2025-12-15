// Package jobs - Background Worker
//
// Chapter 13: Background Jobs
// ===========================
// Worker processes for async tasks

package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Job represents a background job
type Job struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Payload     map[string]interface{} `json:"payload"`
	Attempts    int                    `json:"attempts"`
	MaxAttempts int                    `json:"max_attempts"`
	CreatedAt   time.Time              `json:"created_at"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	ProcessedAt *time.Time             `json:"processed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

// JobResult represents the result of processing a job
type JobResult struct {
	Success bool
	Error   error
}

// JobHandler is a function that processes a job
type JobHandler func(ctx context.Context, job *Job) error

// Worker processes background jobs
type Worker struct {
	redis       *redis.Client
	handlers    map[string]JobHandler
	queues      []string
	concurrency int
	logger      *slog.Logger
	wg          sync.WaitGroup
	stopCh      chan struct{}
}

// WorkerConfig holds worker configuration
type WorkerConfig struct {
	Queues      []string
	Concurrency int
	Logger      *slog.Logger
}

// DefaultWorkerConfig returns default worker configuration
func DefaultWorkerConfig() *WorkerConfig {
	return &WorkerConfig{
		Queues:      []string{"default", "high", "low"},
		Concurrency: 5,
		Logger:      slog.Default(),
	}
}

// NewWorker creates a new worker
func NewWorker(redisClient *redis.Client, config *WorkerConfig) *Worker {
	if config == nil {
		config = DefaultWorkerConfig()
	}

	return &Worker{
		redis:       redisClient,
		handlers:    make(map[string]JobHandler),
		queues:      config.Queues,
		concurrency: config.Concurrency,
		logger:      config.Logger,
		stopCh:      make(chan struct{}),
	}
}

// RegisterHandler registers a handler for a job type
func (w *Worker) RegisterHandler(jobType string, handler JobHandler) {
	w.handlers[jobType] = handler
}

// Start starts the worker
func (w *Worker) Start(ctx context.Context) {
	w.logger.Info("Starting worker", "concurrency", w.concurrency, "queues", w.queues)

	for i := 0; i < w.concurrency; i++ {
		w.wg.Add(1)
		go w.process(ctx, i)
	}
}

// Stop stops the worker gracefully
func (w *Worker) Stop() {
	w.logger.Info("Stopping worker...")
	close(w.stopCh)
	w.wg.Wait()
	w.logger.Info("Worker stopped")
}

// process is the main processing loop for each worker goroutine
func (w *Worker) process(ctx context.Context, workerID int) {
	defer w.wg.Done()

	// Build queue keys with priority
	queueKeys := make([]string, len(w.queues))
	for i, queue := range w.queues {
		queueKeys[i] = "jobs:" + queue
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		default:
			// Block waiting for a job (with timeout)
			result, err := w.redis.BLPop(ctx, 5*time.Second, queueKeys...).Result()
			if err != nil {
				if err == redis.Nil {
					continue // Timeout, try again
				}
				w.logger.Error("Failed to pop job", "error", err)
				time.Sleep(time.Second)
				continue
			}

			// Parse job
			var job Job
			if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
				w.logger.Error("Failed to parse job", "error", err)
				continue
			}

			// Process job
			w.processJob(ctx, &job, workerID)
		}
	}
}

// processJob processes a single job
func (w *Worker) processJob(ctx context.Context, job *Job, workerID int) {
	logger := w.logger.With(
		"job_id", job.ID,
		"job_type", job.Type,
		"worker_id", workerID,
	)

	logger.Info("Processing job")

	// Find handler
	handler, ok := w.handlers[job.Type]
	if !ok {
		logger.Error("No handler for job type")
		w.moveToDeadLetter(ctx, job, "no handler registered")
		return
	}

	// Execute with timeout
	jobCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	startTime := time.Now()
	err := handler(jobCtx, job)
	duration := time.Since(startTime)

	if err != nil {
		job.Attempts++
		job.Error = err.Error()

		logger.Error("Job failed",
			"error", err,
			"attempts", job.Attempts,
			"duration", duration,
		)

		if job.Attempts >= job.MaxAttempts {
			w.moveToDeadLetter(ctx, job, err.Error())
		} else {
			// Retry with exponential backoff
			w.scheduleRetry(ctx, job)
		}
		return
	}

	logger.Info("Job completed", "duration", duration)
	
	// Mark as processed
	now := time.Now()
	job.ProcessedAt = &now
	w.saveProcessedJob(ctx, job)
}

// moveToDeadLetter moves a failed job to the dead letter queue
func (w *Worker) moveToDeadLetter(ctx context.Context, job *Job, reason string) {
	job.Error = reason
	data, _ := json.Marshal(job)
	
	w.redis.RPush(ctx, "jobs:dead_letter", data)
	w.logger.Warn("Job moved to dead letter queue",
		"job_id", job.ID,
		"job_type", job.Type,
		"reason", reason,
	)
}

// scheduleRetry schedules a job for retry
func (w *Worker) scheduleRetry(ctx context.Context, job *Job) {
	// Exponential backoff: 1s, 2s, 4s, 8s, 16s...
	delay := time.Duration(1<<uint(job.Attempts-1)) * time.Second
	if delay > 5*time.Minute {
		delay = 5 * time.Minute
	}

	scheduledAt := time.Now().Add(delay)
	job.ScheduledAt = &scheduledAt

	data, _ := json.Marshal(job)
	
	// Use sorted set for delayed jobs
	w.redis.ZAdd(ctx, "jobs:delayed", redis.Z{
		Score:  float64(scheduledAt.Unix()),
		Member: data,
	})
	
	w.logger.Info("Job scheduled for retry",
		"job_id", job.ID,
		"retry_at", scheduledAt,
		"attempt", job.Attempts,
	)
}

// saveProcessedJob saves a processed job for history
func (w *Worker) saveProcessedJob(ctx context.Context, job *Job) {
	data, _ := json.Marshal(job)
	
	// Keep processed jobs for 7 days
	key := fmt.Sprintf("jobs:processed:%s", job.ID)
	w.redis.Set(ctx, key, data, 7*24*time.Hour)
}

// ============================================================
// DELAYED JOB PROCESSOR
// ============================================================

// StartDelayedProcessor starts the delayed job processor
func (w *Worker) StartDelayedProcessor(ctx context.Context) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-w.stopCh:
				return
			case <-ticker.C:
				w.processDelayedJobs(ctx)
			}
		}
	}()
}

// processDelayedJobs moves due delayed jobs to the processing queue
func (w *Worker) processDelayedJobs(ctx context.Context) {
	now := float64(time.Now().Unix())

	// Get jobs that are due
	jobs, err := w.redis.ZRangeByScore(ctx, "jobs:delayed", &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil || len(jobs) == 0 {
		return
	}

	for _, jobData := range jobs {
		var job Job
		if err := json.Unmarshal([]byte(jobData), &job); err != nil {
			continue
		}

		// Remove from delayed queue
		w.redis.ZRem(ctx, "jobs:delayed", jobData)

		// Add to processing queue
		data, _ := json.Marshal(&job)
		w.redis.RPush(ctx, "jobs:default", data)
	}
}

