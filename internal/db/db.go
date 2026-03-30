package db

import (
	"context"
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
	DSN             string        `split_words:"true"`
}

var db DB
var loadDBOnce sync.Once

type connection struct {
	db *sql.DB
}

type DB interface {
	Query(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) *sql.Row
	Exec(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// LoadDB loads the database connection.
func LoadDB(cfg DBConfig) DB {
	loadDBOnce.Do(func() {
		db = newMySQL(cfg)
	})
	return db
}

// Query executes a query that returns rows.
func (c *connection) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return c.db.QueryContext(ctx, query, args...)
}

// QueryRow executes a query that returns a single row.
func (c *connection) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return c.db.QueryRowContext(ctx, query, args...)
}

// Exec executes a query that does not return rows.
func (c *connection) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return c.db.ExecContext(ctx, query, args...)
}
