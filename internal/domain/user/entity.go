// Package user - User Domain Entity
//
// Chapter 16: Domain-Driven Design
// ================================
// User aggregate root and value objects

package user

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Domain errors
var (
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrInvalidPassword = errors.New("password must be at least 8 characters")
	ErrInvalidName     = errors.New("name cannot be empty")
	ErrUserNotActive   = errors.New("user is not active")
)

// UserStatus represents the status of a user
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
)

// UserRole represents user roles
type UserRole string

const (
	UserRoleCustomer UserRole = "customer"
	UserRoleAdmin    UserRole = "admin"
	UserRoleVendor   UserRole = "vendor"
)

// User is the aggregate root for the user domain
type User struct {
	id           uuid.UUID
	email        Email
	passwordHash string
	firstName    string
	lastName     string
	phone        *Phone
	role         UserRole
	status       UserStatus
	createdAt    time.Time
	updatedAt    time.Time
	
	// Domain events
	events []DomainEvent
}

// NewUser creates a new user with validation
func NewUser(email, password, firstName, lastName string) (*User, error) {
	e, err := NewEmail(email)
	if err != nil {
		return nil, err
	}

	if len(password) < 8 {
		return nil, ErrInvalidPassword
	}

	if strings.TrimSpace(firstName) == "" {
		return nil, ErrInvalidName
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := &User{
		id:           uuid.New(),
		email:        e,
		passwordHash: string(hash),
		firstName:    strings.TrimSpace(firstName),
		lastName:     strings.TrimSpace(lastName),
		role:         UserRoleCustomer,
		status:       UserStatusActive,
		createdAt:    now,
		updatedAt:    now,
		events:       make([]DomainEvent, 0),
	}

	user.AddEvent(UserCreatedEvent{
		UserID:    user.id,
		Email:     user.email.String(),
		CreatedAt: now,
	})

	return user, nil
}

// Reconstitute creates a user from persisted data (no validation)
func Reconstitute(
	id uuid.UUID,
	email string,
	passwordHash string,
	firstName, lastName string,
	phone *string,
	role UserRole,
	status UserStatus,
	createdAt, updatedAt time.Time,
) *User {
	e, _ := NewEmail(email)
	var p *Phone
	if phone != nil {
		p, _ = NewPhone(*phone)
	}

	return &User{
		id:           id,
		email:        e,
		passwordHash: passwordHash,
		firstName:    firstName,
		lastName:     lastName,
		phone:        p,
		role:         role,
		status:       status,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
		events:       make([]DomainEvent, 0),
	}
}

// Getters
func (u *User) ID() uuid.UUID        { return u.id }
func (u *User) Email() Email         { return u.email }
func (u *User) FirstName() string    { return u.firstName }
func (u *User) LastName() string     { return u.lastName }
func (u *User) FullName() string     { return u.firstName + " " + u.lastName }
func (u *User) Phone() *Phone        { return u.phone }
func (u *User) Role() UserRole       { return u.role }
func (u *User) Status() UserStatus   { return u.status }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }
func (u *User) PasswordHash() string { return u.passwordHash }

// IsActive checks if user can perform actions
func (u *User) IsActive() bool {
	return u.status == UserStatusActive
}

// IsAdmin checks if user has admin role
func (u *User) IsAdmin() bool {
	return u.role == UserRoleAdmin
}

// VerifyPassword checks if the password matches
func (u *User) VerifyPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.passwordHash), []byte(password))
	return err == nil
}

// ChangePassword changes the user's password
func (u *User) ChangePassword(currentPassword, newPassword string) error {
	if !u.VerifyPassword(currentPassword) {
		return errors.New("current password is incorrect")
	}

	if len(newPassword) < 8 {
		return ErrInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.passwordHash = string(hash)
	u.updatedAt = time.Now()

	u.AddEvent(PasswordChangedEvent{
		UserID:    u.id,
		ChangedAt: u.updatedAt,
	})

	return nil
}

// UpdateProfile updates the user's profile information
func (u *User) UpdateProfile(firstName, lastName string, phone *string) error {
	if !u.IsActive() {
		return ErrUserNotActive
	}

	if strings.TrimSpace(firstName) == "" {
		return ErrInvalidName
	}

	u.firstName = strings.TrimSpace(firstName)
	u.lastName = strings.TrimSpace(lastName)

	if phone != nil {
		p, err := NewPhone(*phone)
		if err != nil {
			return err
		}
		u.phone = p
	}

	u.updatedAt = time.Now()

	u.AddEvent(ProfileUpdatedEvent{
		UserID:    u.id,
		UpdatedAt: u.updatedAt,
	})

	return nil
}

// ChangeRole changes the user's role (admin action)
func (u *User) ChangeRole(newRole UserRole) {
	oldRole := u.role
	u.role = newRole
	u.updatedAt = time.Now()

	u.AddEvent(RoleChangedEvent{
		UserID:    u.id,
		OldRole:   oldRole,
		NewRole:   newRole,
		ChangedAt: u.updatedAt,
	})
}

// Deactivate deactivates the user account
func (u *User) Deactivate() {
	u.status = UserStatusInactive
	u.updatedAt = time.Now()

	u.AddEvent(UserDeactivatedEvent{
		UserID:       u.id,
		DeactivatedAt: u.updatedAt,
	})
}

// Ban bans the user account
func (u *User) Ban(reason string) {
	u.status = UserStatusBanned
	u.updatedAt = time.Now()

	u.AddEvent(UserBannedEvent{
		UserID:   u.id,
		Reason:   reason,
		BannedAt: u.updatedAt,
	})
}

// Reactivate reactivates a deactivated user
func (u *User) Reactivate() {
	u.status = UserStatusActive
	u.updatedAt = time.Now()

	u.AddEvent(UserReactivatedEvent{
		UserID:      u.id,
		ReactivatedAt: u.updatedAt,
	})
}

// AddEvent adds a domain event
func (u *User) AddEvent(event DomainEvent) {
	u.events = append(u.events, event)
}

// Events returns and clears domain events
func (u *User) Events() []DomainEvent {
	events := u.events
	u.events = make([]DomainEvent, 0)
	return events
}

// ============================================================
// VALUE OBJECTS
// ============================================================

// Email is a value object representing a valid email
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// NewEmail creates a new Email value object with validation
func NewEmail(email string) (Email, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !emailRegex.MatchString(email) {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: email}, nil
}

func (e Email) String() string { return e.value }
func (e Email) Equals(other Email) bool { return e.value == other.value }

// Phone is a value object representing a phone number
type Phone struct {
	value string
}

// NewPhone creates a new Phone value object
func NewPhone(phone string) (*Phone, error) {
	// Basic validation - keep only digits and +
	var cleaned strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' || r == '+' {
			cleaned.WriteRune(r)
		}
	}
	
	value := cleaned.String()
	if len(value) < 7 {
		return nil, errors.New("phone number too short")
	}

	return &Phone{value: value}, nil
}

func (p *Phone) String() string { return p.value }

