package authn

import (
	"strings"

	"server/internal/shared/errors"

	"github.com/gofiber/fiber/v3"
)

type AccessTokenParser interface {
	ParseAccess(token string) (userID string, role string, err error)
}

type Principal struct {
	UserID string
	Role   string
}

const principalKey = "principal"

func New(p AccessTokenParser) fiber.Handler {
	return func(c fiber.Ctx) error {
		v := c.Get("Authorization")
		if v == "" {
			return errors.Unauthorized("missing_auth", nil)
		}
		parts := strings.SplitN(v, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return errors.Unauthorized("invalid_auth", nil)
		}
		uid, role, err := p.ParseAccess(parts[1])
		if err != nil {
			return errors.Unauthorized("invalid_token", err)
		}
		c.Locals(principalKey, Principal{UserID: uid, Role: role})
		return c.Next()
	}
}

func GetPrincipal(c fiber.Ctx) (Principal, bool) {
	v := c.Locals(principalKey)
	p, ok := v.(Principal)
	return p, ok
}
