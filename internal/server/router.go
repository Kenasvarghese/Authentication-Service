package server

import (
	"net/http"

	authHandler "bitbucket.org/kenasvarghese/ke_va/internal/auth/handler"
	authService "bitbucket.org/kenasvarghese/ke_va/internal/auth/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type RouterConfig struct {
	Version string `required:"true" split_words:"true"`
}

// newRouter creates a new router with all routes.
func newRouter(cfg RouterConfig, db db.DB) http.Handler {
	router := chi.NewRouter()
	router.Route("/api/v"+cfg.Version, func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("OK"))
		})
		privateRoutes(r, db)
	})
	return router
}

// privateRoutes sets up the private routes.
func privateRoutes(r chi.Router, db db.DB) {
	validate := validator.New()
	userRepo := userRepo.NewUserRepo(db)
	authService := authService.NewAuthService(userRepo)
	authHandler.NewAuthHandler(r, validate, authService)
}
