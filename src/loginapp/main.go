package main

import (
	"os"

	"bitbucket.org/kenasvarghese/ke_va/internal/config"
	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/server"
)

func main() {
	cfg := config.GetConfig()
	logger := logger.GetLogger(cfg.Logger)
	db := db.LoadDB(cfg.DB)
	server := server.NewServer(cfg.Server, db)

	logger.Info("Server started on :" + cfg.Server.Port)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("Server failed to start: " + err.Error())
		os.Exit(1)
	}

}
