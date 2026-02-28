package rate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"server/internal/shared/errors"
	"server/internal/shared/authn"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Enabled  bool
	Requests int
	Window   time.Duration
	KeyFunc  func(c fiber.Ctx) string
}


func FiberRateLimit(rdb *redis.Client, cfg Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !cfg.Enabled {
			return c.Next()
		}
		if cfg.Requests <= 0 {
			return c.Next()
		}
		w := cfg.Window
		if w <= 0 {
			w = time.Minute
		}

		keyPart := ""
		if cfg.KeyFunc != nil {
			keyPart = cfg.KeyFunc(c)
		} else {
			keyPart = DefaultKey(c)
		}
		if keyPart == "" {
			keyPart = c.IP()
		}
		h := sha256.Sum256([]byte(keyPart))
		key := fmt.Sprintf("rl:%s:%s", hex.EncodeToString(h[:]), c.Path())

		pipe := rdb.TxPipeline()
		incr := pipe.Incr(c.Context(), key)
		pipe.Expire(c.Context(), key, w)
		_, err := pipe.Exec(c.Context())
		if err != nil {
			return errors.Internal("rate_limiter_failed", err)
		}
		if incr.Val() > int64(cfg.Requests) {
			return c.Status(fiber.StatusTooManyRequests).JSON(map[string]any{
				"error": map[string]any{"code": "rate_limited", "message": "too many requests"},
			})
		}
		return c.Next()
	}
}

func DefaultKey(c fiber.Ctx) string {
	if p, ok := authn.GetPrincipal(c); ok && p.UserID != "" {
		return "uid:" + p.UserID
	}
	return "ip:" + c.IP()
}
