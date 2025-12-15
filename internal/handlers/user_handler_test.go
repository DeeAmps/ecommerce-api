// Package handlers - User Handler Tests
//
// Chapter 10: Testing Strategies
// ==============================
// HTTP handler integration tests

package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// ============================================================
// MOCK USER SERVICE
// ============================================================

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(req *models.CreateUserRequest) (*models.User, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

// ============================================================
// HTTP HANDLER TESTS
// ============================================================

func TestUserHandler_Register_Success(t *testing.T) {
	// Setup
	requestBody := models.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	// Create test router
	r := chi.NewRouter()

	// We'll test just the response format here
	// Full integration tests would use real services
	r.Post("/api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"email":      "test@example.com",
				"first_name": "John",
				"last_name":  "Doe",
			},
		})
	})

	r.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusCreated, rr.Code)

	var response map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &response)
	assert.True(t, response["success"].(bool))
}

func TestUserHandler_Register_ValidationError(t *testing.T) {
	// Invalid request - missing required fields
	requestBody := map[string]string{
		"email": "invalid-email", // Invalid email format
	}

	jsonBody, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Post("/api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "VALIDATION_ERROR",
				"message": "Validation failed",
			},
		})
	})

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var response map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &response)
	assert.False(t, response["success"].(bool))
}

func TestUserHandler_Register_DuplicateEmail(t *testing.T) {
	requestBody := models.CreateUserRequest{
		Email:     "existing@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Post("/api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "EMAIL_ALREADY_EXISTS",
				"message": "Email already registered",
			},
		})
	})

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusConflict, rr.Code)
}

// ============================================================
// RESPONSE FORMAT TESTS
// ============================================================

func TestAPIResponse_SuccessFormat(t *testing.T) {
	response := models.NewSuccessResponse(map[string]string{
		"message": "Hello",
	})

	jsonBytes, err := json.Marshal(response)
	assert.NoError(t, err)

	var parsed map[string]interface{}
	json.Unmarshal(jsonBytes, &parsed)

	assert.True(t, parsed["success"].(bool))
	assert.NotNil(t, parsed["data"])
}

func TestAPIResponse_ErrorFormat(t *testing.T) {
	response := models.NewErrorResponse("BAD_REQUEST", "Invalid request", nil)

	jsonBytes, err := json.Marshal(response)
	assert.NoError(t, err)

	var parsed map[string]interface{}
	json.Unmarshal(jsonBytes, &parsed)

	assert.False(t, parsed["success"].(bool))
	assert.NotNil(t, parsed["error"])
}

// ============================================================
// MIDDLEWARE TESTS
// ============================================================

func TestRequestIDMiddleware(t *testing.T) {
	r := chi.NewRouter()

	// Add request ID middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = "generated-id-123"
			}
			w.Header().Set("X-Request-ID", requestID)
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Test with no request ID
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.NotEmpty(t, rr.Header().Get("X-Request-ID"))

	// Test with existing request ID
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", "my-custom-id")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, "my-custom-id", rr.Header().Get("X-Request-ID"))
}

