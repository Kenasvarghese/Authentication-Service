package handler

import (
	"encoding/base64"
	"errors"
	"net/http"

	authService "bitbucket.org/kenasvarghese/ke_va/internal/auth/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/constants"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/utils"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type handler struct {
	authService authService.Service
	validate    *validator.Validate
}

// NewPublicHandler registers a new auth handler.
func NewPublicHandler(r chi.Router, validate *validator.Validate, authService authService.Service) {
	h := &handler{
		validate:    validate,
		authService: authService,
	}
	r.Post("/login", h.Login)
	r.Post("/register", h.Register)
}

// NewPrivateHandler registers a new private auth handler.
func NewPrivateHandler(r chi.Router, validate *validator.Validate, authService authService.Service) {
	h := &handler{
		validate:    validate,
		authService: authService,
	}
	r.Post("/logout", h.Logout)
}

// NewRefreshHandler registers a new refresh handler.
func NewRefreshHandler(r chi.Router, validate *validator.Validate, authService authService.Service) {
	h := &handler{
		validate:    validate,
		authService: authService,
	}
	r.Post("/refresh", h.Refresh)
}

// Login handles the login request.
func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.UserLoginRequest
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	if err := utils.DecodeJSON(r, &req); err != nil {
		logger.Error("auth_handler:Login:Failed to decode JSON", "error", err)
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validate.Struct(req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	token, refreshToken, err := h.authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		if err == domain.ErrUserNotFound {
			utils.ApiError(w, http.StatusNotFound, err.Error())
			return
		}
		if err == domain.ErrInvalidCredentials {
			utils.ApiError(w, http.StatusUnauthorized, err.Error())
			return
		}
		utils.ApiError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     constants.AccessTokenCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(refreshToken),
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	utils.ApiSuccess(w, map[string]string{"message": "User logged in successfully"})

}

// Register handles the register request.
func (h *handler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.UserRegisterRequest
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	if err := utils.DecodeJSON(r, &req); err != nil {
		logger.Error("auth_handler:Register:Failed to decode JSON", "error", err)
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validate.Struct(req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.authService.Register(r.Context(), req.Email, req.Password); err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			utils.ApiError(w, http.StatusConflict, err.Error())
			return
		}
		utils.ApiError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ApiSuccess(w, map[string]string{"message": "User registered successfully"})
}

func (h *handler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	cookie, err := r.Cookie(constants.RefreshTokenCookieName)
	if err != nil {
		logger.Error("auth_handler:Refresh:Failed to get refresh token cookie", "error", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	refreshToken, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		logger.Error("auth_handler:Refresh:Failed to decode refresh token", "error", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	token, newRefreshToken, err := h.authService.Refresh(ctx, refreshToken)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     constants.AccessTokenCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(newRefreshToken),
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	utils.ApiSuccess(w, map[string]string{"message": "Token refreshed successfully"})

}

// Logout handles the logout request.
func (h *handler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	cookie, err := r.Cookie(constants.RefreshTokenCookieName)
	if err != nil {
		logger.Error("auth_handler:Logout:Failed to get refresh token cookie", "error", err)
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	refreshToken, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		logger.Error("auth_handler:Logout:Failed to decode refresh token", "error", err)
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	user := utils.GetUser(ctx)
	if user == nil {
		logger.Error("auth_handler:Logout:Failed to get user from context", "error", "User not found")
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if err := h.authService.Logout(ctx, *user, refreshToken); err != nil {
		utils.ApiError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     constants.AccessTokenCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
	})
	utils.ApiSuccess(w, map[string]string{"message": "User logged out successfully"})
}
