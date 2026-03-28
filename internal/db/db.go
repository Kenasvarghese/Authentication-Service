package db

import (
	"database/sql"
	"sync"
	"time"
)

type DBConfig struct {
	Host            string        `required:"true" split_words:"true"`
	Port            string        `required:"true" split_words:"true"`
	User            string        `required:"true" split_words:"true"`
	Password        string        `required:"true" split_words:"true"`
	Name            string        `required:"true" split_words:"true"`
	MaxIdleConns    int           `default:"25" split_words:"true"`
	MaxOpenConns    int           `default:"100" split_words:"true"`
	ConnMaxLifetime time.Duration `default:"5m" split_words:"true"`
}

var db DB
var loadDBOnce sync.Once

type DB interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// LoadDB loads the database connection.
func LoadDB(cfg DBConfig) DB {
	loadDBOnce.Do(func() {
		db = newMySQL(cfg)
	})
	return db
}
