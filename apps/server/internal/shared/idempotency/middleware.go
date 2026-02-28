package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"server/internal/shared/errors"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Header string
	TTL    time.Duration
	Enabled bool
}

type cachedResponse struct {
	Status int    `json:"status"`
	Body   []byte `json:"body"`
}

func New(rdb *redis.Client, cfg Config) fiber.Handler {
	header := cfg.Header
	if header == "" {
		header = "Idempotency-Key"
	}
	if !cfg.Enabled {
		return func(c fiber.Ctx) error { return c.Next() }
	}
	ttl := cfg.TTL
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}

	return func(c fiber.Ctx) error {
		switch c.Method() {
		case fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch:
			// ok
		default:
			return c.Next()
		}

		key := c.Get(header)
		if key == "" {
			return c.Next()
		}

		h := sha256.Sum256([]byte(key))
		redisKey := "idem:" + hex.EncodeToString(h[:])

		// If cached response exists, replay it.
		if raw, err := rdb.Get(c.Context(), redisKey).Bytes(); err == nil && len(raw) > 0 {
			var cr cachedResponse
			if jsonErr := json.Unmarshal(raw, &cr); jsonErr == nil {
				c.Status(cr.Status)
				return c.Send(cr.Body)
			}
		}

		ok, err := rdb.SetNX(c.Context(), redisKey+":lock", "1", ttl).Result()
		if err != nil {
			return errors.Internal("idempotency_store_failed", err)
		}
		if !ok {
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				if raw, err := rdb.Get(c.Context(), redisKey).Bytes(); err == nil && len(raw) > 0 {
					var cr cachedResponse
					if jsonErr := json.Unmarshal(raw, &cr); jsonErr == nil {
						c.Status(cr.Status)
						return c.Send(cr.Body)
					}
				}
				time.Sleep(50 * time.Millisecond)
			}
			return errors.BadRequest("duplicate_request", nil)
		}
		defer func() {
			_ = rdb.Del(c.Context(), redisKey+":lock").Err()
		}()

		err = c.Next()
		if err != nil {
			return err
		}

		status := c.Response().StatusCode()
		if status >= 200 && status < 300 {
			body := c.Response().Body()
			payload, _ := json.Marshal(cachedResponse{Status: status, Body: body})
			_ = rdb.Set(c.Context(), redisKey, payload, ttl).Err()
		}

		return nil
	}
}
