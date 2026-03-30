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
	r.Get("/google/auth", h.GoogleAuth)
	r.Get("/google/callback", h.GoogleCallback)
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
		if errors.Is(err, domain.ErrUserIsGoogleUser) {
			utils.ApiError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrUserNotFound) {
			utils.ApiError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrInvalidCredentials) {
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
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(refreshToken),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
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
	token, refreshToken, err := h.authService.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			utils.ApiError(w, http.StatusConflict, err.Error())
			return
		}
		utils.ApiError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     constants.AccessTokenCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(refreshToken),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	utils.ApiSuccess(w, map[string]string{"message": "User registered successfully"})
}

// Refresh handles the refresh request.
func (h *handler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	refreshToken, ok := ctx.Value(constants.RefreshTokenKey).([]byte)
	if !ok || refreshToken == nil {
		logger.Error("auth_handler:Refresh:Failed to get refresh token from context", "error", "Refresh token not found")
		utils.ApiError(w, http.StatusUnauthorized, "Unauthorized")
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
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(newRefreshToken),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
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
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	utils.ApiSuccess(w, map[string]string{"message": "User logged out successfully"})
}

// GoogleAuth handles the Google auth request.
func (h *handler) GoogleAuth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authURL, state := h.authService.GoogleAuth(ctx)
	http.SetCookie(w, &http.Cookie{
		Name:     constants.GoogleOAuthStateCookieName,
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// GoogleCallback handles the Google callback request.
func (h *handler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := utils.GetLogger(ctx)
	googleErr := r.URL.Query().Get(constants.GoogleAuthErrorParam)
	if googleErr != "" {
		logger.Error("auth_handler:GoogleCallback:Google error", "error", googleErr)
		http.Redirect(w, r, "/login?error="+googleErr, http.StatusTemporaryRedirect)
		return
	}
	state := r.URL.Query().Get(constants.GoogleAuthSateParam)
	cookie, err := r.Cookie(constants.GoogleOAuthStateCookieName)
	if err != nil {
		logger.Error("auth_handler:GoogleCallback:Failed to get state cookie", "error", err)
		http.Redirect(w, r, "/login?error=Unauthorized", http.StatusTemporaryRedirect)
		return
	}
	if state != cookie.Value {
		logger.Error("auth_handler:GoogleCallback:State mismatch", "error", "State mismatch")
		http.Redirect(w, r, "/login?error=Unauthorized", http.StatusTemporaryRedirect)
		return
	}
	code := r.URL.Query().Get(constants.GoogleAuthCodeURLParam)
	if code == "" {
		logger.Error("auth_handler:GoogleCallback:Failed to get code", "error", "Code not found")
		http.Redirect(w, r, "/login?error=Internal server error", http.StatusTemporaryRedirect)
		return
	}
	userInfo, err := h.authService.GoogleCallback(ctx, code)
	if err != nil {
		http.Redirect(w, r, "/login?error=Internal server error", http.StatusTemporaryRedirect)
		return
	}
	token, refreshToken, isNewUser, err := h.authService.LoginWithGoogle(ctx, userInfo.Email, userInfo.ID)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			http.Redirect(w, r, "/login?error=User already exists", http.StatusTemporaryRedirect)
			return
		}
		http.Redirect(w, r, "/login?error=Internal server error", http.StatusTemporaryRedirect)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     constants.AccessTokenCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     constants.RefreshTokenCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(refreshToken),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	if isNewUser {
		http.Redirect(w, r, "/profile/edit", http.StatusTemporaryRedirect)
	} else {
		http.Redirect(w, r, "/profile", http.StatusTemporaryRedirect)
	}
}
