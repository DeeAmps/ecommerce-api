// Package user - User Domain Events
//
// Chapter 16: Domain-Driven Design
// ================================
// Domain events for the user aggregate

package user

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent interface for all domain events
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	AggregateID() uuid.UUID
}

// UserCreatedEvent is raised when a new user is created
type UserCreatedEvent struct {
	UserID    uuid.UUID
	Email     string
	CreatedAt time.Time
}

func (e UserCreatedEvent) EventName() string      { return "user.created" }
func (e UserCreatedEvent) OccurredAt() time.Time  { return e.CreatedAt }
func (e UserCreatedEvent) AggregateID() uuid.UUID { return e.UserID }

// PasswordChangedEvent is raised when a user changes their password
type PasswordChangedEvent struct {
	UserID    uuid.UUID
	ChangedAt time.Time
}

func (e PasswordChangedEvent) EventName() string      { return "user.password_changed" }
func (e PasswordChangedEvent) OccurredAt() time.Time  { return e.ChangedAt }
func (e PasswordChangedEvent) AggregateID() uuid.UUID { return e.UserID }

// ProfileUpdatedEvent is raised when a user updates their profile
type ProfileUpdatedEvent struct {
	UserID    uuid.UUID
	UpdatedAt time.Time
}

func (e ProfileUpdatedEvent) EventName() string      { return "user.profile_updated" }
func (e ProfileUpdatedEvent) OccurredAt() time.Time  { return e.UpdatedAt }
func (e ProfileUpdatedEvent) AggregateID() uuid.UUID { return e.UserID }

// RoleChangedEvent is raised when a user's role is changed
type RoleChangedEvent struct {
	UserID    uuid.UUID
	OldRole   UserRole
	NewRole   UserRole
	ChangedAt time.Time
}

func (e RoleChangedEvent) EventName() string      { return "user.role_changed" }
func (e RoleChangedEvent) OccurredAt() time.Time  { return e.ChangedAt }
func (e RoleChangedEvent) AggregateID() uuid.UUID { return e.UserID }

// UserDeactivatedEvent is raised when a user is deactivated
type UserDeactivatedEvent struct {
	UserID        uuid.UUID
	DeactivatedAt time.Time
}

func (e UserDeactivatedEvent) EventName() string      { return "user.deactivated" }
func (e UserDeactivatedEvent) OccurredAt() time.Time  { return e.DeactivatedAt }
func (e UserDeactivatedEvent) AggregateID() uuid.UUID { return e.UserID }

// UserBannedEvent is raised when a user is banned
type UserBannedEvent struct {
	UserID   uuid.UUID
	Reason   string
	BannedAt time.Time
}

func (e UserBannedEvent) EventName() string      { return "user.banned" }
func (e UserBannedEvent) OccurredAt() time.Time  { return e.BannedAt }
func (e UserBannedEvent) AggregateID() uuid.UUID { return e.UserID }

// UserReactivatedEvent is raised when a user is reactivated
type UserReactivatedEvent struct {
	UserID        uuid.UUID
	ReactivatedAt time.Time
}

func (e UserReactivatedEvent) EventName() string      { return "user.reactivated" }
func (e UserReactivatedEvent) OccurredAt() time.Time  { return e.ReactivatedAt }
func (e UserReactivatedEvent) AggregateID() uuid.UUID { return e.UserID }

// UserLoggedInEvent is raised when a user logs in
type UserLoggedInEvent struct {
	UserID    uuid.UUID
	IPAddress string
	UserAgent string
	LoggedInAt time.Time
}

func (e UserLoggedInEvent) EventName() string      { return "user.logged_in" }
func (e UserLoggedInEvent) OccurredAt() time.Time  { return e.LoggedInAt }
func (e UserLoggedInEvent) AggregateID() uuid.UUID { return e.UserID }

// LoginFailedEvent is raised when a login attempt fails
type LoginFailedEvent struct {
	Email     string
	IPAddress string
	Reason    string
	FailedAt  time.Time
}

func (e LoginFailedEvent) EventName() string      { return "user.login_failed" }
func (e LoginFailedEvent) OccurredAt() time.Time  { return e.FailedAt }
func (e LoginFailedEvent) AggregateID() uuid.UUID { return uuid.Nil }

