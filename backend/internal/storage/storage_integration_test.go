//go:build integration

package storage

import (
	"context"
	"testing"
	"time"

	"github.com/KrizaFauzi/sentimen-property/backend/internal/config"
)

// Butuh SeaweedFS jalan (make dev-infra) dan env dari .env.
func TestEnsureBuckets_Idempotent(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	c, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := range 2 {
		if err := c.EnsureBuckets(ctx, "it-bucket"); err != nil {
			t.Fatalf("EnsureBuckets call %d: %v", i+1, err)
		}
	}
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}
