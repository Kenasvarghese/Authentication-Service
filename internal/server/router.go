package server

import (
	"net/http"

	authHandler "bitbucket.org/kenasvarghese/ke_va/internal/auth/handler"
	authRepo "bitbucket.org/kenasvarghese/ke_va/internal/auth/repo"
	authService "bitbucket.org/kenasvarghese/ke_va/internal/auth/service"
	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
	userHandler "bitbucket.org/kenasvarghese/ke_va/internal/user/handler"
	userRepo "bitbucket.org/kenasvarghese/ke_va/internal/user/repo"
	userService "bitbucket.org/kenasvarghese/ke_va/internal/user/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type RouterConfig struct {
	Version string `required:"true" split_words:"true"`
}

// newRouter creates a new router with all routes.
func newRouter(cfg RouterConfig, securityProvider security.Provider, logger logger.Logger, db db.DB) http.Handler {
	router := chi.NewRouter()
	basePath := "/api/v" + cfg.Version
	router.Use(InjectLogger(logger))
	router.Route(basePath, func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("OK"))
		})
		publicRoutes(r, securityProvider, db)
		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(securityProvider))
			privateRoutes(r, securityProvider, db)
		})
		r.Group(func(r chi.Router) {
			userRepo := userRepo.NewRepo(db)
			authRepo := authRepo.NewRepo(db)
			authService := authService.NewService(userRepo, securityProvider, authRepo)
			r.Use(RefreshTokenMiddleware(authService))
			refreshRoute(r, authService, db)
		})
	})

	feRoutes(router, basePath)
	return router
}

// publicRoutes sets up the public routes.
func publicRoutes(r chi.Router, securityProvider security.Provider, db db.DB) {
	validate := validator.New()
	userRepo := userRepo.NewRepo(db)
	authRepo := authRepo.NewRepo(db)
	authService := authService.NewService(userRepo, securityProvider, authRepo)
	authHandler.NewPublicHandler(r, validate, authService)
}

// privateRoutes sets up the private routes.
func privateRoutes(r chi.Router, securityProvider security.Provider, db db.DB) {
	validate := validator.New()
	userRepo := userRepo.NewRepo(db)
	authRepo := authRepo.NewRepo(db)
	authService := authService.NewService(userRepo, securityProvider, authRepo)
	authHandler.NewPrivateHandler(r, validate, authService)
	userService := userService.NewService(userRepo)
	userHandler.NewUserHandler(r, userService)
}

// refreshRoute sets up the refresh route.
func refreshRoute(r chi.Router, authService authService.Service, db db.DB) {
	validate := validator.New()
	authHandler.NewRefreshHandler(r, validate, authService)
}
