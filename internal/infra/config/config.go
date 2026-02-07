package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr string
	LogLevel string

	PGHost string
	PGPort int
	PGUser string
	PGPass string
	PGDB   string
	PGSSL  bool

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBQueryTimeout    time.Duration
}

func Load() Config {
	cfg := Config{
		HTTPAddr: getenv("APP_PORT", ":8080"),
		LogLevel: getenv("LOG_LEVEL", "info"),
		PGHost:   getenv("PG_HOST", "localhost"),
		PGPort:   atoi(getenv("PG_PORT", "5432")),
		PGUser:   getenv("PG_USER", "postgres"),
		PGPass:   getenv("PG_PASS", "postgres"),
		PGDB:     getenv("PG_DB", "wallet"),
		PGSSL:    getenv("PG_SSL", "false") == "true",

		DBMaxOpenConns:    atoi(getenv("DB_MAX_OPEN_CONNS", "25")),
		DBMaxIdleConns:    atoi(getenv("DB_MAX_IDLE_CONNS", "25")),
		DBConnMaxLifetime: duration(getenv("DB_CONN_MAX_LIFETIME", "5m"), 5*time.Minute),
		DBQueryTimeout:    duration(getenv("DB_QUERY_TIMEOUT", "3s"), 3*time.Second),
	}
	return cfg
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func duration(s string, def time.Duration) time.Duration {
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (c Config) DSN() string {
	sslMode := "disable"
	if c.PGSSL {
		sslMode = "require"
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.PGUser, c.PGPass, c.PGHost, c.PGPort, c.PGDB, sslMode)
}