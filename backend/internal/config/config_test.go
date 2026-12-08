package config

import (
	"strings"
	"testing"
	"time"
)

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("S3_ENDPOINT", "http://localhost:8333")
	t.Setenv("S3_ACCESS_KEY", "a")
	t.Setenv("S3_SECRET_KEY", "b")
	t.Setenv("ML_API_URL", "http://localhost:8000")
}

func TestLoad_Defaults(t *testing.T) {
	setRequired(t)
	t.Setenv("BACKEND_ADDR", "")
	t.Setenv("JOB_STATUS_TTL_SECONDS", "")
	t.Setenv("S3_REGION", "")
	t.Setenv("S3_BUCKET_DATASETS", "")
	t.Setenv("S3_BUCKET_MODELS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.JobStatusTTL != 7*24*time.Hour {
		t.Errorf("JobStatusTTL = %v, want 168h", cfg.JobStatusTTL)
	}
	if cfg.S3Region != "us-east-1" || cfg.BucketDatasets != "datasets" || cfg.BucketModels != "models" {
		t.Errorf("unexpected S3 defaults: %+v", cfg)
	}
}

func TestLoad_MissingRequired(t *testing.T) {
	setRequired(t)
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("err = %v, want mention of DATABASE_URL", err)
	}
}

func TestLoad_InvalidTTL(t *testing.T) {
	setRequired(t)
	t.Setenv("JOB_STATUS_TTL_SECONDS", "abc")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JOB_STATUS_TTL_SECONDS") {
		t.Fatalf("err = %v, want mention of JOB_STATUS_TTL_SECONDS", err)
	}
}
