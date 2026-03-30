package handler

import (
	"net/http"

	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	userService "bitbucket.org/kenasvarghese/ke_va/internal/user/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/utils"
	"github.com/go-chi/chi/v5"
)

type userHandler struct {
	userService userService.Service
}

// NewUserHandler creates a new user handler.
func NewUserHandler(r chi.Router, userService userService.Service) {
	h := &userHandler{
		userService: userService,
	}
	r.Get("/profile", h.GetProfile)
	r.Patch("/profile", h.UpdateProfile)
}

// GetProfile fetches the profile of the logged in user
func (h *userHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	claims := utils.GetUser(ctx)
	if claims == nil {
		logger.Error("user_handler:GetProfile:Failed to get user from context", "error", "User not found")
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	details, err := h.userService.GetUser(ctx, claims.UserID)
	if err != nil {
		logger.Error("user_handler:GetProfile:Failed to get user from context", "error", err)
		utils.ApiError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	var userProfileResponse domain.UserProfileResponse
	details.MapFromDomain(&userProfileResponse)
	utils.ApiSuccess(w, userProfileResponse)
}

// UpdateProfile updates the profile of the logged in user
func (h *userHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	claims := utils.GetUser(ctx)
	if claims == nil {
		logger.Error("user_handler:UpdateProfile:Failed to get user from context", "error", "User not found")
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req domain.UpdateProfileRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		logger.Error("user_handler:UpdateProfile:Failed to decode request", "error", err)
		utils.ApiError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if claims.IsGoogleUser && req.Email != claims.Email {
		logger.Error("user_handler:UpdateProfile:Failed to update profile", "error", "Email cannot be changed for Google users")
		utils.ApiError(w, http.StatusBadRequest, "Email cannot be changed for Google users")
		return
	}
	err := h.userService.UpdateProfile(ctx, claims.UserID, req)
	if err != nil {
		logger.Error("user_handler:UpdateProfile:Failed to update profile", "error", err)
		utils.ApiError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	utils.ApiSuccess(w, nil)
}
