package main

import (
	"bitbucket.org/kenasvarghese/ke_va/internal/config"
	"bitbucket.org/kenasvarghese/ke_va/internal/db"
)

func main() {
	cfg := config.GetConfig()
	db := db.LoadDB(cfg.DB)
	_ = db
}
