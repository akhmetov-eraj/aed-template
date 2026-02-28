package auth

import (
	"server/internal/config"
	"server/internal/features/auth/adapters"
	"server/internal/features/auth/application"
	"server/internal/features/auth/delivery"
	"server/internal/shared/authn"
	"server/internal/shared/rbac"
	"server/internal/shared/logger"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type accessParser struct{ jwt application.JWTService }

func (p accessParser) ParseAccess(token string) (userID string, role string, err error) {
	uid, r, err := p.jwt.ParseAccess(token)
	return string(uid), r, err
}

func Register(app *fiber.App, cfg config.Config, log *logger.Logger, pg *pgxpool.Pool, rdb *redis.Client) {
	userRepo := &adapters.UserRepo{DB: pg}
	refreshStore := &adapters.RefreshStore{Rdb: rdb}
	jwtSvc := adapters.NewJWT(cfg.Auth.AccessSecret, cfg.Auth.RefreshSecret, cfg.Auth.Issuer)
	hasher := adapters.NewBcryptHasher()

	loginUC := &application.LoginUseCase{
		Users:  userRepo,
		Tokens: refreshStore,
		Hasher: hasher,
		JWT:    jwtSvc,
	}

	refreshUC := &application.RefreshUseCase{
		Users:  userRepo,
		Tokens: refreshStore,
		JWT:    jwtSvc,
	}

	logoutUC := &application.LogoutUseCase{Tokens: refreshStore}

	h := &delivery.Handler{Login: loginUC, Refresh: refreshUC, Logout: logoutUC}

	api := app.Group("/api")
	v1 := api.Group("/v1")

	h.Register(v1)

	// Protected example routes.
	protected := v1.Group("/me", authn.New(accessParser{jwt: jwtSvc}))
	protected.Get("/profile", func(c fiber.Ctx) error {
		p, _ := authn.GetPrincipal(c)
		return c.JSON(map[string]any{"userId": p.UserID, "role": p.Role})
	})
	protected.Get("/admin", rbac.RequireRoles("admin"), func(c fiber.Ctx) error {
		return c.JSON(map[string]any{"ok": true})
	})

	_ = log
}
