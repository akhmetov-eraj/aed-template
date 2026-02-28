//go:build integration

package integration

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"server/internal/app"
	"server/internal/config"
	"server/internal/shared/logger"
)

func TestSmoke_HealthAndOpenAPI(t *testing.T) {
	cfg := config.MustLoad()
	log := logger.New(cfg.Env)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Build HTTP app without starting network listener.
	// NOTE: BuildHTTP requires live redis; integration env should provide it.
	a, err := app.Build(ctx, cfg, log)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	req := httptest.NewRequest("GET", "/health/live", nil)
	resp, err := a.HTTPTest(req)
	if err != nil {
		t.Fatalf("test req: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	req2 := httptest.NewRequest("GET", "/openapi.yaml", nil)
	resp2, err := a.HTTPTest(req2)
	if err != nil {
		t.Fatalf("test req2: %v", err)
	}
	if resp2.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp2.StatusCode)
	}
}
