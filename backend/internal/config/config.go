// Package config membaca konfigurasi backend dari environment variable.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// DefaultAddr adalah alamat listen backend jika BACKEND_ADDR kosong.
const DefaultAddr = ":8080"

// Config adalah seluruh konfigurasi runtime backend.
type Config struct {
	Addr           string
	DatabaseURL    string
	RedisURL       string
	S3Endpoint     string
	S3Region       string
	S3AccessKey    string
	S3SecretKey    string
	BucketDatasets string
	BucketModels   string
	MLAPIURL       string
	JobStatusTTL   time.Duration
}

// Load membaca Config dari environment. Variabel wajib yang kosong menghasilkan error.
func Load() (Config, error) {
	var errs []error
	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s wajib diisi", key))
		}
		return v
	}

	cfg := Config{
		Addr:           withDefault("BACKEND_ADDR", DefaultAddr),
		DatabaseURL:    required("DATABASE_URL"),
		RedisURL:       required("REDIS_URL"),
		S3Endpoint:     required("S3_ENDPOINT"),
		S3Region:       withDefault("S3_REGION", "us-east-1"),
		S3AccessKey:    required("S3_ACCESS_KEY"),
		S3SecretKey:    required("S3_SECRET_KEY"),
		BucketDatasets: withDefault("S3_BUCKET_DATASETS", "datasets"),
		BucketModels:   withDefault("S3_BUCKET_MODELS", "models"),
		MLAPIURL:       required("ML_API_URL"),
	}

	ttl, err := strconv.Atoi(withDefault("JOB_STATUS_TTL_SECONDS", "604800"))
	if err != nil || ttl <= 0 {
		errs = append(errs, errors.New("JOB_STATUS_TTL_SECONDS harus bilangan bulat positif"))
	}
	cfg.JobStatusTTL = time.Duration(ttl) * time.Second

	return cfg, errors.Join(errs...)
}

func withDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
