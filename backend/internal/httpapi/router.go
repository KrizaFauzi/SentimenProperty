// Package httpapi berisi router dan handler HTTP backend.
package httpapi

import "net/http"

// Deps adalah dependensi yang dibutuhkan router.
type Deps struct {
	Checks map[string]HealthCheck
	Jobs   JobQueue
}

// NewRouter membangun handler HTTP untuk seluruh rute /api.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/livez", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("GET /api/health", healthHandler(d.Checks))
	mux.Handle("POST /api/jobs/ping", enqueuePingHandler(d.Jobs))
	mux.Handle("GET /api/jobs/{id}", getJobHandler(d.Jobs))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "rute tidak ditemukan")
	})
	return mux
}
