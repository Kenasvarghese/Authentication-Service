package main

import (
	"os"

	"bitbucket.org/kenasvarghese/ke_va/internal/config"
	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
	"bitbucket.org/kenasvarghese/ke_va/internal/server"
)

func main() {
	cfg := config.GetConfig()
	logger := logger.GetLogger(cfg.Logger)
	db := db.LoadDB(cfg.DB)
	securityProvider := security.NewProvider(cfg.Security)
	server := server.NewServer(cfg.ServerConfig, securityProvider, logger, db)

	logger.Info("Server started on :" + cfg.ServerConfig.Port)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("Server failed to start: " + err.Error())
		os.Exit(1)
	}

}
