// Package models - Category Models
//
// Chapter 3: Category Entity
// ==========================
// Categories support hierarchical structure

package models

import (
	"time"

	"github.com/google/uuid"
)

// Category represents a product category
type Category struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Slug            string     `json:"slug"`
	Description     *string    `json:"description,omitempty"`
	ParentID        *uuid.UUID `json:"parent_id,omitempty"`
	SortOrder       int        `json:"sort_order"`
	MetaTitle       *string    `json:"meta_title,omitempty"`
	MetaDescription *string    `json:"meta_description,omitempty"`
	ImageURL        *string    `json:"image_url,omitempty"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Relationships
	Parent   *Category  `json:"parent,omitempty"`
	Children []Category `json:"children,omitempty"`
}

// IsTopLevel returns true if this is a top-level category
func (c *Category) IsTopLevel() bool {
	return c.ParentID == nil
}

// CategoryTree represents a hierarchical category structure
type CategoryTree struct {
	Category
	Children []*CategoryTree `json:"children,omitempty"`
}

// CreateCategoryRequest represents the payload for creating a category
type CreateCategoryRequest struct {
	Name            string `json:"name" validate:"required,max=100"`
	Description     string `json:"description,omitempty"`
	ParentID        string `json:"parent_id,omitempty" validate:"omitempty,uuid"`
	SortOrder       int    `json:"sort_order,omitempty"`
	MetaTitle       string `json:"meta_title,omitempty" validate:"max=255"`
	MetaDescription string `json:"meta_description,omitempty"`
	ImageURL        string `json:"image_url,omitempty" validate:"omitempty,url,max=500"`
	IsActive        bool   `json:"is_active"`
}

// UpdateCategoryRequest represents the payload for updating a category
type UpdateCategoryRequest struct {
	Name            *string `json:"name,omitempty" validate:"omitempty,max=100"`
	Description     *string `json:"description,omitempty"`
	ParentID        *string `json:"parent_id,omitempty" validate:"omitempty,uuid"`
	SortOrder       *int    `json:"sort_order,omitempty"`
	MetaTitle       *string `json:"meta_title,omitempty" validate:"omitempty,max=255"`
	MetaDescription *string `json:"meta_description,omitempty"`
	ImageURL        *string `json:"image_url,omitempty" validate:"omitempty,url,max=500"`
	IsActive        *bool   `json:"is_active,omitempty"`
}

