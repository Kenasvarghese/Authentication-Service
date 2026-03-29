package config

import (
	"sync"

	"bitbucket.org/kenasvarghese/ke_va/internal/db"
	"bitbucket.org/kenasvarghese/ke_va/internal/logger"
	"bitbucket.org/kenasvarghese/ke_va/internal/security"
	"bitbucket.org/kenasvarghese/ke_va/internal/server"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DB       db.DBConfig
	Server   server.ServerConfig
	Logger   logger.LogConfig
	Security security.SecurityConfig
}

// loadConfigOnce is a function that loads the configuration once and returns it.
var loadConfigOnce = sync.OnceValues(func() (Config, error) {
	return loadConfig()
})

// GetConfig returns the configuration.
func GetConfig() Config {
	cfg, err := loadConfigOnce()
	if err != nil {
		panic(err)
	}
	return cfg
}

// loadConfig loads the configuration from environment variables.
func loadConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
