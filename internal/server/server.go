package server

import (
	"fmt"
	"net/http"
	"time"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
)

type ServerConfig struct {
	Host         string        `required:"true" split_words:"true"`
	Port         string        `required:"true" split_words:"true"`
	ReadTimeout  time.Duration `required:"true" split_words:"true"`
	WriteTimeout time.Duration `required:"true" split_words:"true"`
	RouterConfig
}

// NewServer creates a new HTTP server.
func NewServer(cfg ServerConfig, securityProvider security.Provider, logger logger.Logger, db db.DB) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      newRouter(cfg.RouterConfig, securityProvider, logger, db),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
}
