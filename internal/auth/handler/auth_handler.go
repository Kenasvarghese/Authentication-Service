package handler

import (
	"net/http"

	authService "bitbucket.org/kenasvarghese/ke_va/internal/auth/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/domain"
	"bitbucket.org/kenasvarghese/ke_va/internal/utils"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type handler struct {
	authService authService.Service
	validate    *validator.Validate
}

// NewAuthHandler creates a new auth handler.
func NewAuthHandler(r chi.Router, validate *validator.Validate, authService authService.Service) {
	h := &handler{
		validate:    validate,
		authService: authService,
	}
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/register", h.Register)
		r.Post("/logout", h.Logout)
	})
}

// Login handles the login request.
func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.UserLoginRequest
	ctx := r.Context()
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validate.Struct(req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, err := h.authService.Login(ctx, req.Email, req.Password)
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
	utils.ApiSuccess(w, map[string]string{"message": "User logged in successfully"})

}

// Register handles the register request.
func (h *handler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.UserRegisterRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validate.Struct(req); err != nil {
		utils.ApiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.authService.Register(r.Context(), req.Email, req.Password); err != nil {
		if err == domain.ErrUserAlreadyExists {
			utils.ApiError(w, http.StatusConflict, err.Error())
			return
		}
		utils.ApiError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ApiSuccess(w, map[string]string{"message": "User registered successfully"})
}

func (h *handler) Logout(w http.ResponseWriter, r *http.Request) {

}
