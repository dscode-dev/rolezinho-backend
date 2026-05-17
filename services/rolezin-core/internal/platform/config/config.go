package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config carrega o ambiente. Valores faltando críticos lançam panic
// no boot (fail-fast).
type Config struct {
	AppEnv           string
	HTTPPort         string
	DatabaseURL      string
	DatabaseMaxConns int
	RedisURL         string
	RabbitURL        string
	RabbitExchange   string
	InternalToken    string
	LogLevel         string
}

func MustLoad() *Config {
	_ = godotenv.Load()
	cfg := &Config{
		AppEnv:           getenv("APP_ENV", "development"),
		HTTPPort:         getenv("HTTP_PORT", "8080"),
		DatabaseURL:      mustenv("DATABASE_URL"),
		DatabaseMaxConns: getenvInt("DATABASE_MAX_CONNS", 20),
		RedisURL:         getenv("REDIS_URL", "redis://redis:6379"),
		RabbitURL:        getenv("RABBITMQ_URL", ""),
		RabbitExchange:   getenv("RABBITMQ_EXCHANGE", "rolezin.events"),
		InternalToken:    mustenv("INTERNAL_TOKEN"),
		LogLevel:         getenv("LOG_LEVEL", "info"),
	}
	if len(cfg.InternalToken) < 24 {
		panic("INTERNAL_TOKEN deve ter >= 24 chars")
	}
	return cfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func mustenv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		panic(fmt.Sprintf("env %s is required", k))
	}
	return v
}
