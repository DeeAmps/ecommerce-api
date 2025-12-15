// Package user - User HTTP Handler
//
// Chapter 17: Modular Architecture
// ================================
// HTTP handlers for user module

package user

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/yourusername/go-ecommerce/internal/middleware"
	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/observability"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// Handler handles HTTP requests for user module
type Handler struct {
	service *Service
	logger  *observability.Logger
}

// NewHandler creates a new user handler
func NewHandler(service *Service, logger *observability.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers HTTP routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		// Public routes
		r.Post("/", h.CreateUser)

		// Protected routes (require auth)
		r.Group(func(r chi.Router) {
			// Note: Add auth middleware here
			r.Get("/", h.ListUsers)
			r.Get("/me", h.GetCurrentUser)
			r.Put("/me", h.UpdateCurrentUser)
			r.Put("/me/password", h.ChangePassword)
			r.Get("/{id}", h.GetUser)
			r.Delete("/{id}", h.DeleteUser)
		})
	})
}

// CreateUser handles user registration
// POST /users
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeValidation, "Invalid request body")
		return
	}

	user, err := h.service.CreateUser(r.Context(), &req)
	if err != nil {
		switch err {
		case ErrEmailExists:
			utils.RespondError(w, http.StatusConflict, models.ErrCodeAlreadyExists, "Email already registered")
		case ErrInvalidPassword:
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeValidation, err.Error())
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(user))
}

// GetUser retrieves a user by ID
// GET /users/{id}
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	user, err := h.service.GetUserByID(r.Context(), userID)
	if err != nil {
		if err == ErrUserNotFound {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "User not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user))
}

// GetCurrentUser retrieves the current authenticated user
// GET /users/me
func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondError(w, http.StatusUnauthorized, models.ErrCodeUnauthorized, "Not authenticated")
		return
	}

	user, err := h.service.GetUserByID(r.Context(), claims.UserID.String())
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user))
}

// UpdateCurrentUser updates the current authenticated user
// PUT /users/me
func (h *Handler) UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondError(w, http.StatusUnauthorized, models.ErrCodeUnauthorized, "Not authenticated")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeValidation, "Invalid request body")
		return
	}

	user, err := h.service.UpdateUser(r.Context(), claims.UserID.String(), &req)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user))
}

// ChangePassword changes the current user's password
// PUT /users/me/password
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondError(w, http.StatusUnauthorized, models.ErrCodeUnauthorized, "Not authenticated")
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeValidation, "Invalid request body")
		return
	}

	if err := h.service.ChangePassword(r.Context(), claims.UserID.String(), &req); err != nil {
		if err == ErrInvalidPassword {
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeValidation, err.Error())
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Password changed successfully",
	}))
}

// ListUsers retrieves users with pagination
// GET /users?page=1&page_size=20&status=active&role=customer&search=john
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page := 1
	if p := query.Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	pageSize := 20
	if ps := query.Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	filter := &UserFilter{
		Status: query.Get("status"),
		Role:   query.Get("role"),
		Search: query.Get("search"),
	}

	users, total, err := h.service.ListUsers(r.Context(), filter, page, pageSize)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	pagination := &models.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	utils.RespondJSON(w, http.StatusOK, models.NewPaginatedResponse(users, pagination))
}

// DeleteUser deletes a user
// DELETE /users/{id}
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	if err := h.service.DeleteUser(r.Context(), userID); err != nil {
		if err == ErrUserNotFound {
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

