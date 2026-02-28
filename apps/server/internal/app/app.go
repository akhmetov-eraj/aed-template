package app

import (
	"context"
	"net/http"
	"time"

	"server/internal/config"
	"server/internal/infrastructure/postgres"
	"server/internal/infrastructure/redis"
	"server/internal/shared/otel"
	"server/internal/shared/logger"

	"github.com/gofiber/fiber/v3"
)

type App struct {
	cfg config.Config
	log *logger.Logger
	http *fiber.App

	closeFns []func(context.Context) error
}

func (a *App) HTTPTest(req *http.Request) (*http.Response, error) {
	return a.http.Test(req)
}

func Build(ctx context.Context, cfg config.Config, log *logger.Logger) (*App, error) {
	otelShutdown, err := otel.Init(ctx, otel.Config{
		Enabled:     cfg.OTel.Enabled,
		EndpointURL: cfg.OTel.OTLPEndpoint,
		ServiceName: cfg.OTel.ServiceName,
	})
	if err != nil {
		return nil, err
	}

	pg, pgClose, err := postgres.New(cfg.Postgres.DSN)
	if err != nil {
		_ = otelShutdown(context.Background())
		return nil, err
	}

	rdb, rClose, err := redis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		_ = pgClose(context.Background())
		_ = otelShutdown(context.Background())
		return nil, err
	}

	h := BuildHTTP(cfg, log, pg, rdb)

	return &App{
		cfg: cfg,
		log: log,
		http: h,
		closeFns: []func(context.Context) error{otelShutdown, rClose, pgClose},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.http.ShutdownWithContext(shutdownCtx)
		for i := len(a.closeFns) - 1; i >= 0; i-- {
			_ = a.closeFns[i](shutdownCtx)
		}
	}()

	addr := a.cfg.HTTP.Host + ":" + a.cfg.HTTP.Port
	return a.http.Listen(addr)
}
