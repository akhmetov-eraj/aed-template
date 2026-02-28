package app

import (
	"time"

	"server/internal/config"
	"server/internal/features/auth"
	"server/internal/infrastructure/health"
	"server/internal/infrastructure/openapi"
	"server/internal/shared/idempotency"
	"server/internal/shared/errors"
	"server/internal/shared/logger"
	"server/internal/shared/metrics"
	"server/internal/shared/otel"
	"server/internal/shared/rate"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/trace"
)

func BuildHTTP(cfg config.Config, log *logger.Logger, pg *pgxpool.Pool, rdb *redis.Client) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: errors.FiberErrorHandler(log),
	})

	app.Use(requestid.New())
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(accessLog(log))

	if cfg.OTel.Enabled {
		app.Use(otel.FiberMiddleware())
	}

	app.Use(rate.FiberRateLimit(rdb, rate.Config{
		Enabled:  cfg.RateLimit.Enabled,
		Requests: cfg.RateLimit.Requests,
		Window:   cfg.RateLimit.Window,
	}))
	app.Use(idempotency.New(rdb, idempotency.Config{Enabled: cfg.Idempotency.Enabled, TTL: cfg.Idempotency.TTL}))

	metrics.Register(app)
	openapi.Register(app)

	health.Register(app, pg, rdb)

	auth.Register(app, cfg, log, pg, rdb)

	return app
}

func accessLog(log *logger.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		dur := time.Since(start)

		log.Info("http_request",
			logger.Str("request_id", c.Get("X-Request-ID")),
			logger.Str("trace_id", trace.SpanContextFromContext(c.Context()).TraceID().String()),
			logger.Str("span_id", trace.SpanContextFromContext(c.Context()).SpanID().String()),
			logger.Str("method", c.Method()),
			logger.Str("path", c.Path()),
			logger.Int("status", c.Response().StatusCode()),
			logger.Int64("duration_ms", dur.Milliseconds()),
		)
		return err
	}
}
