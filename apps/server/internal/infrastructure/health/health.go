package health

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Register(app *fiber.App, pg *pgxpool.Pool, rdb *redis.Client) {
	h := app.Group("/health")
		h.Get("/live", func(c fiber.Ctx) error {
		return c.SendStatus(200)
	})

	h.Get("/ready", func(c fiber.Ctx) error {
		ctx := context.Background()
		if err := pg.Ping(ctx); err != nil {
			return c.Status(503).JSON(map[string]any{"status": "not_ready"})
		}
		if err := rdb.Ping(ctx).Err(); err != nil {
			return c.Status(503).JSON(map[string]any{"status": "not_ready"})
		}
		return c.JSON(map[string]any{"status": "ready"})
	})
}
