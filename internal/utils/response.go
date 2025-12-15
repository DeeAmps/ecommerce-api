// Package utils contains utility functions used across the application
//
// Chapter 3: Response Utilities
// =============================
// Standardized HTTP response helpers

package utils

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// RespondJSON writes a JSON response with the given status code
func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Error().Err(err).Msg("Failed to encode JSON response")
		}
	}
}

// RespondError writes a standardized error response
func RespondError(w http.ResponseWriter, status int, code, message string) {
	response := models.NewErrorResponse(code, message, nil)
	RespondJSON(w, status, response)
}

// RespondErrorWithDetails writes an error response with additional details
func RespondErrorWithDetails(w http.ResponseWriter, status int, code, message string, details map[string]interface{}) {
	response := models.NewErrorResponse(code, message, details)
	RespondJSON(w, status, response)
}

// RespondValidationError writes a validation error response
func RespondValidationError(w http.ResponseWriter, errors map[string]string) {
	details := make(map[string]interface{})
	for k, v := range errors {
		details[k] = v
	}
	response := models.NewErrorResponse(models.ErrCodeValidation, "Validation failed", details)
	RespondJSON(w, http.StatusBadRequest, response)
}

// RespondInternalError logs the error and returns a generic error response
func RespondInternalError(w http.ResponseWriter, err error) {
	log.Error().Err(err).Msg("Internal server error")
	RespondError(w, http.StatusInternalServerError, models.ErrCodeInternal, "An internal error occurred")
}

// RespondNotFound writes a 404 not found response
func RespondNotFound(w http.ResponseWriter, resource string) {
	RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, resource+" not found")
}

// RespondUnauthorized writes a 401 unauthorized response
func RespondUnauthorized(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Authentication required"
	}
	RespondError(w, http.StatusUnauthorized, models.ErrCodeUnauthorized, message)
}

// RespondForbidden writes a 403 forbidden response
func RespondForbidden(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Access denied"
	}
	RespondError(w, http.StatusForbidden, models.ErrCodeForbidden, message)
}

// RespondNoContent writes a 204 no content response
func RespondNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// RespondCreated writes a 201 created response
func RespondCreated(w http.ResponseWriter, data interface{}) {
	RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(data))
}

// RespondOK writes a 200 OK response
func RespondOK(w http.ResponseWriter, data interface{}) {
	RespondJSON(w, http.StatusOK, models.NewSuccessResponse(data))
}

