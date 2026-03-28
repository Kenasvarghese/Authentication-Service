package server

import (
	"net/http"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"github.com/go-chi/chi/v5"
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
	})
	return router
}
