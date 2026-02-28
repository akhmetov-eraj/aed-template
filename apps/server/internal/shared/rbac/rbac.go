package rbac

import (
	"server/internal/shared/authn"
	"server/internal/shared/errors"

	"github.com/gofiber/fiber/v3"
)

func RequireRoles(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := authn.GetPrincipal(c)
		if !ok {
			return errors.Unauthorized("missing_principal", nil)
		}
		for _, r := range roles {
			if p.Role == r {
				return c.Next()
			}
		}
		return errors.Forbidden("forbidden", nil)
	}
}
