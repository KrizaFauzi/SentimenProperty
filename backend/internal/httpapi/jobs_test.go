package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/KrizaFauzi/sentimen-property/backend/internal/queue"
)

type fakeJobs struct {
	enqueueErr error
	jobs       map[string]queue.Status
}

func (f *fakeJobs) Enqueue(_ context.Context, jobType string, _ any) (string, error) {
	if f.enqueueErr != nil {
		return "", f.enqueueErr
	}
	return "job-1", nil
}

func (f *fakeJobs) Get(_ context.Context, id string) (queue.Status, bool, error) {
	st, ok := f.jobs[id]
	return st, ok, nil
}

func post(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
	return rec
}

func TestEnqueuePing(t *testing.T) {
	rec := post(t, NewRouter(Deps{Jobs: &fakeJobs{}}), "/api/jobs/ping")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("code = %d, want 202", rec.Code)
	}
	if body := decode[map[string]string](t, rec); body["id"] != "job-1" {
		t.Fatalf("body = %v", body)
	}
}

func TestEnqueuePing_QueueDown(t *testing.T) {
	rec := post(t, NewRouter(Deps{Jobs: &fakeJobs{enqueueErr: errors.New("redis down")}}), "/api/jobs/ping")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d, want 500", rec.Code)
	}
	if body := decode[errorBody](t, rec); body.Error.Code != "queue_unavailable" {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestGetJob(t *testing.T) {
	jobs := &fakeJobs{jobs: map[string]queue.Status{"job-1": {ID: "job-1", Type: "ping", Status: "running", Progress: 50}}}
	rec := get(t, NewRouter(Deps{Jobs: jobs}), "/api/jobs/job-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	if st := decode[queue.Status](t, rec); st.Status != "running" || st.Progress != 50 {
		t.Fatalf("status = %+v", st)
	}
}

func TestGetJob_NotFound(t *testing.T) {
	rec := get(t, NewRouter(Deps{Jobs: &fakeJobs{}}), "/api/jobs/missing")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 404", rec.Code)
	}
	if body := decode[errorBody](t, rec); body.Error.Code != "job_not_found" {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
