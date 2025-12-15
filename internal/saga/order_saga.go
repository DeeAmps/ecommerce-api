// Package saga - Order Saga
//
// Chapter 18: Event-Driven Architecture
// =====================================
// Saga pattern for distributed transactions

package saga

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// SagaState represents the state of a saga
type SagaState string

const (
	SagaStateStarted     SagaState = "started"
	SagaStateProcessing  SagaState = "processing"
	SagaStateCompleted   SagaState = "completed"
	SagaStateFailed      SagaState = "failed"
	SagaStateCompensated SagaState = "compensated"
)

// Step represents a saga step
type Step struct {
	Name       string
	Execute    func(ctx context.Context, data interface{}) error
	Compensate func(ctx context.Context, data interface{}) error
	Completed  bool
	Error      error
}

// Saga represents a saga orchestration
type Saga struct {
	ID           string
	Name         string
	State        SagaState
	Steps        []*Step
	CurrentStep  int
	Data         interface{}
	StartedAt    time.Time
	CompletedAt  *time.Time
	Error        string
	logger       *slog.Logger
}

// NewSaga creates a new saga
func NewSaga(name string, logger *slog.Logger) *Saga {
	return &Saga{
		ID:          uuid.New().String(),
		Name:        name,
		State:       SagaStateStarted,
		Steps:       make([]*Step, 0),
		CurrentStep: 0,
		StartedAt:   time.Now(),
		logger:      logger,
	}
}

// AddStep adds a step to the saga
func (s *Saga) AddStep(step *Step) *Saga {
	s.Steps = append(s.Steps, step)
	return s
}

// Execute executes the saga
func (s *Saga) Execute(ctx context.Context, data interface{}) error {
	s.Data = data
	s.State = SagaStateProcessing

	s.logger.Info("Starting saga",
		"saga_id", s.ID,
		"saga_name", s.Name,
		"steps", len(s.Steps),
	)

	// Execute steps in order
	for i, step := range s.Steps {
		s.CurrentStep = i

		s.logger.Info("Executing step",
			"saga_id", s.ID,
			"step", step.Name,
			"step_index", i,
		)

		if err := step.Execute(ctx, data); err != nil {
			s.logger.Error("Step failed",
				"saga_id", s.ID,
				"step", step.Name,
				"error", err,
			)

			step.Error = err
			s.State = SagaStateFailed
			s.Error = err.Error()

			// Compensate executed steps
			if compensateErr := s.compensate(ctx, i-1); compensateErr != nil {
				s.logger.Error("Compensation failed",
					"saga_id", s.ID,
					"error", compensateErr,
				)
				return fmt.Errorf("saga failed and compensation failed: %w", compensateErr)
			}

			s.State = SagaStateCompensated
			return fmt.Errorf("saga failed: %w", err)
		}

		step.Completed = true
		s.logger.Info("Step completed",
			"saga_id", s.ID,
			"step", step.Name,
		)
	}

	now := time.Now()
	s.CompletedAt = &now
	s.State = SagaStateCompleted

	s.logger.Info("Saga completed",
		"saga_id", s.ID,
		"saga_name", s.Name,
		"duration", time.Since(s.StartedAt),
	)

	return nil
}

// compensate runs compensation for completed steps in reverse order
func (s *Saga) compensate(ctx context.Context, fromStep int) error {
	s.logger.Info("Starting compensation",
		"saga_id", s.ID,
		"from_step", fromStep,
	)

	var errs []error

	for i := fromStep; i >= 0; i-- {
		step := s.Steps[i]
		if !step.Completed || step.Compensate == nil {
			continue
		}

		s.logger.Info("Compensating step",
			"saga_id", s.ID,
			"step", step.Name,
			"step_index", i,
		)

		if err := step.Compensate(ctx, s.Data); err != nil {
			s.logger.Error("Compensation step failed",
				"saga_id", s.ID,
				"step", step.Name,
				"error", err,
			)
			errs = append(errs, fmt.Errorf("step %s: %w", step.Name, err))
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

// ============================================================
// ORDER SAGA
// ============================================================

// OrderSagaData holds data for the order saga
type OrderSagaData struct {
	OrderID         string
	UserID          string
	Items           []OrderItem
	TotalAmount     float64
	PaymentIntentID string
	InventoryReserved bool
	PaymentCharged    bool
}

// OrderItem represents an item in the order saga
type OrderItem struct {
	ProductID string
	Quantity  int
	Price     float64
}

// OrderSagaServices holds service dependencies for the order saga
type OrderSagaServices struct {
	InventoryService InventoryService
	PaymentService   PaymentService
	OrderService     OrderServiceInterface
	NotificationService NotificationService
	Logger           *slog.Logger
}

// InventoryService interface for inventory operations
type InventoryService interface {
	ReserveStock(ctx context.Context, items []OrderItem) error
	ReleaseStock(ctx context.Context, items []OrderItem) error
}

// PaymentService interface for payment operations
type PaymentService interface {
	ChargePayment(ctx context.Context, amount float64, paymentIntentID string) error
	RefundPayment(ctx context.Context, paymentIntentID string, amount float64) error
}

// OrderServiceInterface interface for order operations
type OrderServiceInterface interface {
	ConfirmOrder(ctx context.Context, orderID string) error
	CancelOrder(ctx context.Context, orderID string, reason string) error
}

// NotificationService interface for notifications
type NotificationService interface {
	SendOrderConfirmation(ctx context.Context, orderID, userID string) error
}

// CreateOrderSaga creates the order saga with all steps
func CreateOrderSaga(services *OrderSagaServices) *Saga {
	saga := NewSaga("create_order", services.Logger)

	// Step 1: Reserve Inventory
	saga.AddStep(&Step{
		Name: "reserve_inventory",
		Execute: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			if err := services.InventoryService.ReserveStock(ctx, d.Items); err != nil {
				return fmt.Errorf("failed to reserve inventory: %w", err)
			}
			d.InventoryReserved = true
			return nil
		},
		Compensate: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			if d.InventoryReserved {
				return services.InventoryService.ReleaseStock(ctx, d.Items)
			}
			return nil
		},
	})

	// Step 2: Charge Payment
	saga.AddStep(&Step{
		Name: "charge_payment",
		Execute: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			if err := services.PaymentService.ChargePayment(ctx, d.TotalAmount, d.PaymentIntentID); err != nil {
				return fmt.Errorf("failed to charge payment: %w", err)
			}
			d.PaymentCharged = true
			return nil
		},
		Compensate: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			if d.PaymentCharged {
				return services.PaymentService.RefundPayment(ctx, d.PaymentIntentID, d.TotalAmount)
			}
			return nil
		},
	})

	// Step 3: Confirm Order
	saga.AddStep(&Step{
		Name: "confirm_order",
		Execute: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			return services.OrderService.ConfirmOrder(ctx, d.OrderID)
		},
		Compensate: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			return services.OrderService.CancelOrder(ctx, d.OrderID, "saga compensation")
		},
	})

	// Step 4: Send Notification (no compensation needed)
	saga.AddStep(&Step{
		Name: "send_notification",
		Execute: func(ctx context.Context, data interface{}) error {
			d := data.(*OrderSagaData)
			// Notification failure shouldn't fail the saga
			if err := services.NotificationService.SendOrderConfirmation(ctx, d.OrderID, d.UserID); err != nil {
				services.Logger.Warn("Failed to send notification", "error", err)
			}
			return nil
		},
		Compensate: nil, // No compensation for notifications
	})

	return saga
}

// ============================================================
// SAGA COORDINATOR
// ============================================================

// SagaCoordinator manages saga execution and persistence
type SagaCoordinator struct {
	store  SagaStore
	logger *slog.Logger
}

// SagaStore interface for saga persistence
type SagaStore interface {
	Save(ctx context.Context, saga *SagaRecord) error
	Get(ctx context.Context, sagaID string) (*SagaRecord, error)
	Update(ctx context.Context, saga *SagaRecord) error
}

// SagaRecord represents a saga record for persistence
type SagaRecord struct {
	ID          string
	Name        string
	State       SagaState
	Data        []byte
	CurrentStep int
	Error       string
	StartedAt   time.Time
	CompletedAt *time.Time
}

// NewSagaCoordinator creates a new saga coordinator
func NewSagaCoordinator(store SagaStore, logger *slog.Logger) *SagaCoordinator {
	return &SagaCoordinator{
		store:  store,
		logger: logger,
	}
}

// Execute executes a saga with persistence
func (sc *SagaCoordinator) Execute(ctx context.Context, saga *Saga, data interface{}) error {
	// Save initial state
	record := &SagaRecord{
		ID:          saga.ID,
		Name:        saga.Name,
		State:       saga.State,
		CurrentStep: saga.CurrentStep,
		StartedAt:   saga.StartedAt,
	}
	if err := sc.store.Save(ctx, record); err != nil {
		return fmt.Errorf("failed to save saga: %w", err)
	}

	// Execute saga
	err := saga.Execute(ctx, data)

	// Update final state
	record.State = saga.State
	record.CurrentStep = saga.CurrentStep
	record.CompletedAt = saga.CompletedAt
	record.Error = saga.Error
	if updateErr := sc.store.Update(ctx, record); updateErr != nil {
		sc.logger.Error("Failed to update saga state", "error", updateErr)
	}

	return err
}

