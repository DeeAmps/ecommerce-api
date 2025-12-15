// Package handlers contains HTTP request handlers
//
// Chapter 3: HTTP Handlers
// ========================
// Handlers process HTTP requests, validate input,
// call services, and return responses

package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// RegisterRoutes registers all user routes
func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		// Public routes
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
		r.Post("/forgot-password", h.ForgotPassword)
		r.Post("/reset-password", h.ResetPassword)

		// Protected routes (require authentication)
		// These will be wrapped with auth middleware in Chapter 4
		r.Get("/", h.List)           // Admin only
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)  // Admin only
		r.Post("/{id}/change-password", h.ChangePassword)
	})
}

// Register handles user registration
// POST /api/v1/users/register
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	// Create user
	user, err := h.userService.Register(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailAlreadyExists):
			utils.RespondError(w, http.StatusConflict, models.ErrCodeConflict, "Email already exists")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	// Return created user
	utils.RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(user.ToResponse()))
}

// Login handles user authentication
// POST /api/v1/users/login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	user, err := h.userService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidCredentials):
			utils.RespondError(w, http.StatusUnauthorized, models.ErrCodeUnauthorized, "Invalid email or password")
		case errors.Is(err, services.ErrAccountLocked):
			utils.RespondError(w, http.StatusForbidden, models.ErrCodeForbidden, "Account is locked. Please try again later")
		case errors.Is(err, services.ErrAccountInactive):
			utils.RespondError(w, http.StatusForbidden, models.ErrCodeForbidden, "Account is inactive")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	// TODO: Generate JWT tokens (Chapter 4)
	response := &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  "todo-generate-jwt",
		RefreshToken: "todo-generate-refresh-token",
		ExpiresIn:    900, // 15 minutes
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(response))
}

// GetByID retrieves a user by ID
// GET /api/v1/users/{id}
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid user ID")
		return
	}

	user, err := h.userService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "User not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user.ToResponse()))
}

// Update updates a user's profile
// PUT /api/v1/users/{id}
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid user ID")
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	user, err := h.userService.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "User not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user.ToResponse()))
}

// Delete removes a user
// DELETE /api/v1/users/{id}
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "User not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "User deleted successfully",
	}))
}

// List returns a paginated list of users
// GET /api/v1/users?page=1&page_size=20
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	pagination := models.DefaultPagination()

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 100 {
			pagination.PageSize = pageSize
		}
	}

	users, err := h.userService.List(r.Context(), pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	// Convert to responses
	responses := make([]*models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(responses, pagination),
	))
}

// ChangePassword handles password change
// POST /api/v1/users/{id}/change-password
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid user ID")
		return
	}

	var req models.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	if err := h.userService.ChangePassword(r.Context(), id, req.CurrentPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "User not found")
		case errors.Is(err, services.ErrPasswordMismatch):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Current password is incorrect")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Password changed successfully",
	}))
}

// ForgotPassword initiates password reset
// POST /api/v1/users/forgot-password
func (h *UserHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ForgotPasswordRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	// Always return success to prevent email enumeration
	if err := h.userService.InitiatePasswordReset(r.Context(), req.Email); err != nil {
		// Log error but don't expose it
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "If an account with that email exists, a password reset link has been sent",
	}))
}

// ResetPassword completes password reset
// POST /api/v1/users/reset-password
func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ResetPasswordRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	if err := h.userService.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		if errors.Is(err, services.ErrTokenExpired) {
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Reset token is invalid or expired")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Password reset successfully",
	}))
}

