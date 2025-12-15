// Package models - Address Models
//
// Chapter 4: User Addresses
// =========================
// Shipping and billing address management

package models

import (
	"time"

	"github.com/google/uuid"
)

// AddressType represents the type of address
type AddressType string

const (
	AddressTypeShipping AddressType = "shipping"
	AddressTypeBilling  AddressType = "billing"
)

// Address represents a user's address
type Address struct {
	ID           uuid.UUID   `json:"id"`
	UserID       uuid.UUID   `json:"user_id"`
	Type         AddressType `json:"type"`
	IsDefault    bool        `json:"is_default"`
	FirstName    string      `json:"first_name"`
	LastName     string      `json:"last_name"`
	Company      *string     `json:"company,omitempty"`
	AddressLine1 string      `json:"address_line1"`
	AddressLine2 *string     `json:"address_line2,omitempty"`
	City         string      `json:"city"`
	State        *string     `json:"state,omitempty"`
	PostalCode   string      `json:"postal_code"`
	Country      string      `json:"country"` // ISO 3166-1 alpha-2
	Phone        *string     `json:"phone,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// FullName returns the full name for the address
func (a *Address) FullName() string {
	return a.FirstName + " " + a.LastName
}

// FormattedAddress returns a formatted multi-line address string
func (a *Address) FormattedAddress() string {
	lines := []string{}
	lines = append(lines, a.FullName())
	if a.Company != nil && *a.Company != "" {
		lines = append(lines, *a.Company)
	}
	lines = append(lines, a.AddressLine1)
	if a.AddressLine2 != nil && *a.AddressLine2 != "" {
		lines = append(lines, *a.AddressLine2)
	}
	
	cityLine := a.City
	if a.State != nil && *a.State != "" {
		cityLine += ", " + *a.State
	}
	cityLine += " " + a.PostalCode
	lines = append(lines, cityLine)
	lines = append(lines, a.Country)
	
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

// CreateAddressRequest represents the payload for creating an address
type CreateAddressRequest struct {
	Type         string  `json:"type" validate:"required,oneof=shipping billing"`
	IsDefault    bool    `json:"is_default"`
	FirstName    string  `json:"first_name" validate:"required,max=100"`
	LastName     string  `json:"last_name" validate:"required,max=100"`
	Company      *string `json:"company,omitempty" validate:"omitempty,max=100"`
	AddressLine1 string  `json:"address_line1" validate:"required,max=255"`
	AddressLine2 *string `json:"address_line2,omitempty" validate:"omitempty,max=255"`
	City         string  `json:"city" validate:"required,max=100"`
	State        *string `json:"state,omitempty" validate:"omitempty,max=100"`
	PostalCode   string  `json:"postal_code" validate:"required,max=20"`
	Country      string  `json:"country" validate:"required,len=2"`
	Phone        *string `json:"phone,omitempty" validate:"omitempty,max=20"`
}

// UpdateAddressRequest represents the payload for updating an address
type UpdateAddressRequest struct {
	IsDefault    *bool   `json:"is_default,omitempty"`
	FirstName    *string `json:"first_name,omitempty" validate:"omitempty,max=100"`
	LastName     *string `json:"last_name,omitempty" validate:"omitempty,max=100"`
	Company      *string `json:"company,omitempty" validate:"omitempty,max=100"`
	AddressLine1 *string `json:"address_line1,omitempty" validate:"omitempty,max=255"`
	AddressLine2 *string `json:"address_line2,omitempty" validate:"omitempty,max=255"`
	City         *string `json:"city,omitempty" validate:"omitempty,max=100"`
	State        *string `json:"state,omitempty" validate:"omitempty,max=100"`
	PostalCode   *string `json:"postal_code,omitempty" validate:"omitempty,max=20"`
	Country      *string `json:"country,omitempty" validate:"omitempty,len=2"`
	Phone        *string `json:"phone,omitempty" validate:"omitempty,max=20"`
}

