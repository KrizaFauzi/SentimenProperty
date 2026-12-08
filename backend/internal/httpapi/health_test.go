package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type healthBody struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func ok(context.Context) error { return nil }

func TestHealth_AllOK(t *testing.T) {
	h := NewRouter(Deps{Checks: map[string]HealthCheck{"a": ok, "b": ok}})
	rec := get(t, h, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	body := decode[healthBody](t, rec)
	if body.Status != "ok" || body.Checks["a"] != "ok" || body.Checks["b"] != "ok" {
		t.Fatalf("body = %+v", body)
	}
}

func TestHealth_OneFails(t *testing.T) {
	h := NewRouter(Deps{Checks: map[string]HealthCheck{
		"a": ok,
		"b": func(context.Context) error { return errors.New("down") },
	}})
	rec := get(t, h, "/api/health")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d, want 503", rec.Code)
	}
	body := decode[healthBody](t, rec)
	if body.Status != "degraded" || body.Checks["b"] != "down" || body.Checks["a"] != "ok" {
		t.Fatalf("body = %+v", body)
	}
}

func TestHealth_TimesOut(t *testing.T) {
	h := NewRouter(Deps{Checks: map[string]HealthCheck{
		"slow": func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
	}})
	start := time.Now()
	rec := get(t, h, "/api/health")
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("took %v, want <= 3s", d)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d, want 503", rec.Code)
	}
	if body := decode[healthBody](t, rec); !strings.Contains(body.Checks["slow"], "deadline") {
		t.Fatalf("checks.slow = %q, want deadline error", body.Checks["slow"])
	}
}

func TestLivez(t *testing.T) {
	rec := get(t, NewRouter(Deps{}), "/api/livez")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func TestUnknownRoute(t *testing.T) {
	rec := get(t, NewRouter(Deps{}), "/api/nope")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 404", rec.Code)
	}
	if body := decode[errorBody](t, rec); body.Error.Code != "not_found" || body.Error.Message == "" {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
