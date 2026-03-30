package db

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// newMySQL creates a new MySQL database connection.
func newMySQL(cfg DBConfig) DB {
	dsn := cfg.DSN
	if dsn == "" {
		log.Println("Creating DSN from config")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)
	}
	dsn, err := parseMySQLDSN(dsn)
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetMaxOpenConns(cfg.MaxOpenConns)

	if err := db.Ping(); err != nil {
		panic(err)
	}
	return &connection{db: db}
}

// parseMySQLDSN converts a mysql:// URL to a go-sql-driver DSN string.
func parseMySQLDSN(raw string) (string, error) {
	if !strings.HasPrefix(raw, "mysql://") {
		return raw, nil // already in driver format
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid DSN URL: %w", err)
	}

	user := u.User.Username()
	password, _ := u.User.Password()
	host := u.Host // includes port, e.g. host:3306
	dbName := strings.TrimPrefix(u.Path, "/")

	return fmt.Sprintf("%s:%s@tcp(%s)/%s?tls=false&parseTime=true&allowNativePasswords=true",
		user, password, host, dbName), nil
}
