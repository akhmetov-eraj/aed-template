package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env string

	HTTP struct {
		Host string
		Port string
	}

	Postgres struct {
		DSN string
	}

	Redis struct {
		Addr string
		Password string
		DB int
	}

	Auth struct {
		AccessSecret string
		RefreshSecret string
		Issuer string
	}

	RateLimit struct {
		Enabled bool
		Requests int
		Window time.Duration
	}

	Idempotency struct {
		Enabled bool
		TTL time.Duration
	}

	OTel struct {
		Enabled bool
		OTLPEndpoint string
		ServiceName string
	}
}

func MustLoad() Config {
	var cfg Config
	cfg.Env = getenv("APP_ENV", "dev")

	cfg.HTTP.Host = getenv("HTTP_HOST", "0.0.0.0")
	cfg.HTTP.Port = getenv("HTTP_PORT", "8080")

	cfg.Postgres.DSN = getenv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")

	cfg.Redis.Addr = getenv("REDIS_ADDR", "localhost:6379")
	cfg.Redis.Password = getenv("REDIS_PASSWORD", "")
	cfg.Redis.DB = mustAtoi(getenv("REDIS_DB", "0"))

	cfg.Auth.AccessSecret = getenv("AUTH_ACCESS_SECRET", "change-me")
	cfg.Auth.RefreshSecret = getenv("AUTH_REFRESH_SECRET", "change-me")
	cfg.Auth.Issuer = getenv("AUTH_ISSUER", "server")

	cfg.RateLimit.Enabled = mustBool(getenv("RATE_LIMIT_ENABLED", "true"))
	cfg.RateLimit.Requests = mustAtoi(getenv("RATE_LIMIT_REQUESTS", "100"))
	cfg.RateLimit.Window = mustDuration(getenv("RATE_LIMIT_WINDOW", "1m"))

	cfg.Idempotency.Enabled = mustBool(getenv("IDEMPOTENCY_ENABLED", "true"))
	cfg.Idempotency.TTL = mustDuration(getenv("IDEMPOTENCY_TTL", "10m"))

	cfg.OTel.Enabled = mustBool(getenv("OTEL_ENABLED", "false"))
	cfg.OTel.OTLPEndpoint = getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	cfg.OTel.ServiceName = getenv("OTEL_SERVICE_NAME", "server")

	if cfg.Auth.AccessSecret == "change-me" || cfg.Auth.RefreshSecret == "change-me" {
		log.Printf("WARN: using default auth secrets; set AUTH_ACCESS_SECRET/AUTH_REFRESH_SECRET")
	}

	return cfg
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func mustAtoi(v string) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Fatalf("invalid int env value: %v", err)
	}
	return n
}

func mustBool(v string) bool {
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Fatalf("invalid bool env value: %v", err)
	}
	return b
}

func mustDuration(v string) time.Duration {
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Fatalf("invalid duration env value: %v", err)
	}
	return d
}
