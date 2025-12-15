// Package utils - Validation Utilities
//
// Chapter 5: Input Validation
// ===========================
// Using go-playground/validator for request validation

package utils

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Global validator instance
var validate *validator.Validate

func init() {
	validate = validator.New()

	// Use JSON tag names in error messages
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validators here
	// Example: validate.RegisterValidation("customtag", customValidator)
}

// Validate validates a struct and returns a map of field errors
func Validate(s interface{}) map[string]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	errors := make(map[string]string)

	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		errors[field] = getErrorMessage(err)
	}

	return errors
}

// ValidateVar validates a single variable
func ValidateVar(field interface{}, tag string) error {
	return validate.Var(field, tag)
}

// getErrorMessage returns a human-readable error message
func getErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		if err.Type().Kind() == reflect.String {
			return "Must be at least " + err.Param() + " characters"
		}
		return "Must be at least " + err.Param()
	case "max":
		if err.Type().Kind() == reflect.String {
			return "Must be at most " + err.Param() + " characters"
		}
		return "Must be at most " + err.Param()
	case "uuid":
		return "Must be a valid UUID"
	case "url":
		return "Must be a valid URL"
	case "numeric":
		return "Must be a valid number"
	case "gt":
		return "Must be greater than " + err.Param()
	case "gte":
		return "Must be greater than or equal to " + err.Param()
	case "lt":
		return "Must be less than " + err.Param()
	case "lte":
		return "Must be less than or equal to " + err.Param()
	case "oneof":
		return "Must be one of: " + err.Param()
	case "nefield":
		return "Must not be equal to " + err.Param()
	case "eqfield":
		return "Must be equal to " + err.Param()
	default:
		return "Invalid value"
	}
}

// ValidateEmail validates an email address
func ValidateEmail(email string) bool {
	return validate.Var(email, "required,email") == nil
}

// ValidateUUID validates a UUID string
func ValidateUUID(id string) bool {
	return validate.Var(id, "required,uuid") == nil
}

// ValidatePassword validates a password meets requirements
func ValidatePassword(password string) map[string]string {
	errors := make(map[string]string)

	if len(password) < 8 {
		errors["length"] = "Password must be at least 8 characters"
	}
	if len(password) > 72 {
		errors["length"] = "Password must be at most 72 characters"
	}

	// Additional password requirements can be added here
	// hasUpper := false
	// hasLower := false
	// hasDigit := false
	// hasSpecial := false

	return errors
}

