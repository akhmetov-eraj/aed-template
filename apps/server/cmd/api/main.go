package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"server/internal/app"
	"server/internal/config"
	"server/internal/shared/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg.Env)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, err := app.Build(ctx, cfg, log)
	if err != nil {
		log.Fatal("build app failed", logger.Err(err))
	}

	if err := a.Run(ctx); err != nil {
		log.Fatal("run failed", logger.Err(err))
	}
}
