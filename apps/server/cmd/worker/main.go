package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"server/internal/config"
	"server/internal/shared/logger"
)

func main() {
	_ = context.Background()
	_ = config.MustLoad
	_ = logger.New

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
}
