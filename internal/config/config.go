package config

import (
	"os"
	"strings"
)

// Config holds application configuration sourced from environment variables.
type Config struct {
	AppEnv       string
	HTTPAddr     string
	DBDSN        string
	RedisAddr    string
	KafkaBrokers string
}

// Load reads environment variables and applies sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:       getEnv("APP_ENV", "local"),
		HTTPAddr:     getEnv("HTTP_ADDR", ":8083"),
		DBDSN:        getEnv("DB_DSN", "postgres://booking:booking@localhost:5433/booking?sslmode=disable"),
		RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
		KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if val, ok := os.LookupEnv(key); ok {
		val = strings.TrimSpace(val)
		if val != "" {
			return val
		}
	}
	return def
}
