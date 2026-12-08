# Tech Stack Init Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Kerangka monorepo (SvelteKit + Go + Python ML + Postgres/PostGIS + Redis + SeaweedFS) yang semua layanannya jalan dan terbukti saling terhubung, tanpa logika bisnis.

**Architecture:** Go adalah satu-satunya pintu masuk dari browser. Go memanggil FastAPI untuk permintaan cepat dan mengirim job berat lewat Redis Streams ke worker Python. File (dataset/model) disimpan di SeaweedFS lewat API S3. Frontend adalah SPA statis yang di-serve nginx dan mem-proxy `/api` ke Go.

**Tech Stack:** SvelteKit/Svelte 5/TS, Tailwind v4, bun, Leaflet + Geoman, Chart.js + chartjs-chart-wordcloud; Go 1.27 (`net/http`, pgx/v5, goose/v3, aws-sdk-go-v2, go-redis/v9, slog, air); Python 3.13 + uv (FastAPI, uvicorn, redis, boto3, pydantic-settings, scikit-learn, pandas, ruff, pytest, fakeredis); postgis/postgis:17-3.5, redis:8-alpine, chrislusf/seaweedfs; Docker Compose.

**Spec:** `docs/superpowers/specs/2026-12-08-tech-stack-init-design.md`

## Global Constraints

- Tanpa logika bisnis, tanpa auth, tanpa tabel domain. Satu-satunya migrasi: `00001_enable_postgis.sql` (`CREATE EXTENSION IF NOT EXISTS postgis;`).
- Tailwind **v4 saja** via `@tailwindcss/vite`; tidak ada `tailwind.config.js`.
- Package manager: **bun** (frontend), **uv** (ml), Go modules (backend).
- Go module: `github.com/KrizaFauzi/sentimen-property/backend`; HTTP pakai `net/http` standar.
- Error API: `{"error": {"code": "snake_case", "message": "..."}}`; sukses tanpa envelope.
- Stream `ml:jobs`, group `ml-workers`; status di hash `ml:job:{id}`, TTL 7 hari (604800 detik).
- Field status: `type`, `status` (`queued|running|done|failed`), `progress` (0–100), `message`, `attempts`, `created_at`, `updated_at` (RFC3339 UTC).
- `JOB_CLAIM_IDLE` default 300 detik, `JOB_MAX_ATTEMPTS` default 3.
- Bucket: `datasets`, `models`.
- Docker dipecah per image: `docker/<image>/compose.yaml` (+ Dockerfile/file pendukung). Root `docker-compose.yaml` hanya berisi `include:`. Path relatif di file include di-resolve dari folder file itu, jadi `env_file: ../../.env` dan `build.context: ../../<app>` dengan `dockerfile: ../docker/<app>/Dockerfile`. Volume bernama dideklarasikan di file compose image pemiliknya.
- Port host (semua di-bind ke `127.0.0.1`): frontend dev 5173, frontend nginx 3000, backend 8080, ml-api 8000, postgres 5432, redis 6379, seaweedfs S3 8333.
- `.env.example` memakai hostname `localhost`; compose menimpa hostname via `environment:`.
- Commit diakhiri baris `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

### Variabel env (nama dikunci di sini)

| Var | Default dev |
|---|---|
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `sentimen` / `sentimen` / `sentimen` |
| `DATABASE_URL` | `postgres://sentimen:sentimen@localhost:5432/sentimen?sslmode=disable` |
| `REDIS_URL` | `redis://localhost:6379/0` |
| `S3_ENDPOINT` | `http://localhost:8333` |
| `S3_REGION` | `us-east-1` |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | `devaccess` / `devsecret123` |
| `S3_BUCKET_DATASETS` / `S3_BUCKET_MODELS` | `datasets` / `models` |
| `ML_API_URL` | `http://localhost:8000` |
| `BACKEND_ADDR` | `:8080` |
| `JOB_STATUS_TTL_SECONDS` | `604800` |
| `JOB_CLAIM_IDLE_SECONDS` | `300` |
| `JOB_MAX_ATTEMPTS` | `3` |

## Review Focus

1. **Satu dependensi mati atau hang** → `/api/health` tetap membalas dalam ~2 detik dengan 503, dan menyebut check yang gagal (bukan hang). Diuji di Task 2.
2. **ID job tidak dikenal/kedaluwarsa** → `GET /api/jobs/{id}` 404 dengan error envelope `job_not_found`. Diuji di Task 3.
3. **Pesan rusak di stream** (tanpa `type`, `payload` bukan JSON) → job `failed`, di-`XACK`, worker tidak crash. Diuji di Task 5.
4. **Worker mati di tengah job** → pesan diklaim ulang setelah idle; melewati `JOB_MAX_ATTEMPTS` → `failed`. Diuji di Task 5.
5. **Backend restart saat bucket sudah ada** → `EnsureBuckets` idempoten (error "already owned/exists" diabaikan). Diuji di Task 2 (integrasi).

---

### Task 1: Infra dasar (compose infra, env, gitignore, Makefile)

**Files:**
- Create: `.gitignore`, `.env.example`, `docker-compose.yaml`, `docker/postgres/compose.yaml`, `docker/redis/compose.yaml`, `docker/seaweedfs/compose.yaml`, `docker/seaweedfs/entrypoint.sh`, `Makefile`

**Interfaces:**
- Produces: layanan compose `postgres`, `redis`, `seaweedfs` dengan healthcheck; target `make dev-infra`, `make down`.

- [ ] **Step 1: Tulis `.gitignore`** — `.env`, `node_modules/`, `frontend/build/`, `frontend/.svelte-kit/`, `backend/tmp/`, `ml/.venv/`, `__pycache__/`, `.pytest_cache/`, `.ruff_cache/`. Jangan abaikan `.env.example`.
- [ ] **Step 2: Tulis `.env.example`** dengan semua variabel di tabel Global Constraints.
- [ ] **Step 3: Tulis compose per image** — satu file per layanan di `docker/<image>/compose.yaml`, dan root `docker-compose.yaml` berisi `include:` ketiganya:
  - `postgres`: `postgis/postgis:17-3.5`, env `POSTGRES_*`, volume `pgdata`, port `127.0.0.1:5432:5432`, healthcheck `pg_isready -U $$POSTGRES_USER`.
  - `redis`: `redis:8-alpine`, `command: redis-server --appendonly yes`, volume `redisdata`, port 6379, healthcheck `redis-cli ping`.
  - `seaweedfs`: `chrislusf/seaweedfs`, entrypoint `docker/seaweedfs/entrypoint.sh` (di-mount read-only) yang menulis `/etc/seaweedfs/s3.json` dari `S3_ACCESS_KEY`/`S3_SECRET_KEY` (satu identity, actions `Admin, Read, Write, List, Tagging`) lalu `exec weed server -dir=/data -s3 -s3.config=/etc/seaweedfs/s3.json`. Volume `seaweeddata`, port 8333, healthcheck `wget -qO- http://localhost:9333/cluster/status`.
  - Semua layanan memakai `env_file: ../../.env`.
- [ ] **Step 4: Tulis `Makefile`** dengan target `dev-infra` (`docker compose up -d postgres redis seaweedfs`) dan `down` (`docker compose down`). Target lain ditambahkan di task berikutnya.
- [ ] **Step 5: Verifikasi**

Run: `docker compose config --services`
Expected: `postgres`, `redis`, `seaweedfs` (include ter-resolve dari root).

Run: `cp .env.example .env && make dev-infra && docker compose ps`
Expected: ketiga layanan `healthy` (tunggu ≤60 detik).

Run: `docker compose exec postgres psql -U sentimen -c 'select 1'` dan `docker compose exec redis redis-cli ping`
Expected: `1` dan `PONG`.

- [ ] **Step 6: Commit** — `chore: add infra compose services, env template, makefile`

---

### Task 2: Backend — config, health, adapter infra

**Files:**
- Create: `backend/go.mod`, `backend/cmd/api/main.go`, `backend/internal/config/config.go`, `backend/internal/httpapi/{router.go,errors.go,health.go}`, `backend/internal/db/{db.go,migrations/00001_enable_postgis.sql}`, `backend/internal/storage/storage.go`, `backend/internal/mlclient/client.go`, `backend/.air.toml`
- Test: `backend/internal/config/config_test.go`, `backend/internal/httpapi/health_test.go`, `backend/internal/storage/storage_integration_test.go` (build tag `integration`)

Catatan: migrasi disimpan di `internal/db/migrations/` (bukan `backend/migrations/` seperti di spec) agar bisa di-`//go:embed` dari package `db`.

**Interfaces:**
- Produces:
  - `config.Load() (config.Config, error)`; `Config{Addr, DatabaseURL, RedisURL, S3Endpoint, S3Region, S3AccessKey, S3SecretKey, BucketDatasets, BucketModels, MLAPIURL string; JobStatusTTL time.Duration}`. Var wajib yang kosong → error yang menyebut nama var.
  - `httpapi.HealthCheck func(ctx context.Context) error`
  - `httpapi.Deps{Checks map[string]HealthCheck; Jobs JobQueue}` (`JobQueue` didefinisikan di Task 3; di task ini field boleh nil)
  - `httpapi.NewRouter(d Deps) http.Handler` — rute `GET /api/livez`, `GET /api/health`.
  - `httpapi.writeError(w http.ResponseWriter, status int, code, message string)`
  - `db.Open(ctx, url string) (*pgxpool.Pool, error)`; `db.Migrate(ctx, pool *pgxpool.Pool) error` (goose, embed FS, dialect postgres, via `stdlib.OpenDBFromPool`)
  - `storage.New(ctx, cfg config.Config) (*storage.Client, error)`; `(*Client).EnsureBuckets(ctx, names ...string) error`; `(*Client).Ping(ctx) error` (ListBuckets). S3 client dengan `UsePathStyle = true` dan `BaseEndpoint = S3Endpoint`.
  - `mlclient.New(baseURL string, hc *http.Client) *mlclient.Client`; `(*Client).Health(ctx) error` (GET `/health`, non-200 → error)

- [ ] **Step 1: `go mod init`, tulis test gagal**

`config_test.go`:
- `TestLoad_Defaults`: set semua var wajib via `t.Setenv`, `JOB_STATUS_TTL_SECONDS` kosong → `cfg.JobStatusTTL == 7*24*time.Hour`, `cfg.Addr == ":8080"` jika `BACKEND_ADDR` kosong.
- `TestLoad_MissingRequired`: `DATABASE_URL` kosong → error mengandung `"DATABASE_URL"`.

`health_test.go` (pakai `httptest`):
- `TestHealth_AllOK`: dua check return nil → 200, body `{"status":"ok","checks":{"a":"ok","b":"ok"}}`.
- `TestHealth_OneFails`: check `b` return `errors.New("down")` → 503, `status=="degraded"`, `checks.b=="down"`.
- `TestHealth_TimesOut`: check `slow` menunggu `<-ctx.Done()` lalu return `ctx.Err()` → respons ≤ 3 detik, 503, `checks.slow` mengandung `"deadline"`.
- `TestLivez`: `GET /api/livez` → 200.
- `TestUnknownRoute`: `GET /api/nope` → 404 dengan body `{"error":{"code":"not_found",...}}`.

- [ ] **Step 2: Run** `cd backend && go test ./...` → FAIL (simbol belum ada).
- [ ] **Step 3: Implementasi** `config`, `httpapi` (check dijalankan paralel, tiap check `context.WithTimeout` 2 detik; route fallback `/` → 404 envelope), `db`, `storage` (`EnsureBuckets` mengabaikan error `BucketAlreadyOwnedByYou`/`BucketAlreadyExists`), `mlclient`.
- [ ] **Step 4: Run** `go test ./...` → PASS.
- [ ] **Step 5: `main.go`** — load config → slog JSON → `db.Open` + `db.Migrate` → `storage.New` + `EnsureBuckets(BucketDatasets, BucketModels)` → redis client (`redis.ParseURL`) → checks `postgres` (pool.Ping), `redis` (Ping), `storage` (Ping), `ml_api` (Health) → `http.Server` dengan graceful shutdown pada SIGINT/SIGTERM. Jika argumen pertama `healthcheck`: GET `http://127.0.0.1:8080/api/livez`, exit 0/1 (untuk healthcheck image distroless).
- [ ] **Step 6: Integration test** `storage_integration_test.go` (`//go:build integration`): `EnsureBuckets(ctx, "it-bucket")` dipanggil **dua kali** tanpa error, lalu `Ping` nil. Run: `go test -tags integration ./internal/storage/` dengan infra Task 1 jalan dan env dari `.env` → PASS.
- [ ] **Step 7: Air** — `go get -tool github.com/air-verse/air@latest`; `.air.toml` build `./cmd/api` ke `tmp/api`. Tambah target Makefile `dev-be` (`cd backend && set -a && . ../.env && set +a && go tool air`).
- [ ] **Step 8: Verifikasi manual** — `make dev-be`, lalu `curl -s localhost:8080/api/health`
  Expected: 503 dengan `postgres`, `redis`, `storage` = `"ok"` dan `ml_api` berisi error koneksi (ml-api belum ada). `docker compose exec postgres psql -U sentimen -c '\dx'` menampilkan `postgis`.
- [ ] **Step 9: Commit** — `feat(backend): config, health endpoint, postgres/s3/ml adapters`

---

### Task 3: Backend — antrean job & endpoint job

**Files:**
- Create: `backend/internal/queue/queue.go`, `backend/internal/httpapi/jobs.go`
- Modify: `backend/internal/httpapi/router.go`, `backend/cmd/api/main.go`
- Test: `backend/internal/queue/queue_test.go`, `backend/internal/httpapi/jobs_test.go`

**Interfaces:**
- Consumes: `httpapi.Deps`, `writeError` (Task 2).
- Produces:
  - konstanta `queue.Stream = "ml:jobs"`, `queue.Group = "ml-workers"`, `queue.StatusKey(id string) string` → `"ml:job:"+id`
  - `queue.Status{ID string \`json:"id"\`; Type string \`json:"type"\`; Status string \`json:"status"\`; Progress int \`json:"progress"\`; Message string \`json:"message"\`; Attempts int \`json:"attempts"\`; CreatedAt string \`json:"created_at"\`; UpdatedAt string \`json:"updated_at"\`}`
  - `queue.New(rdb redis.UniversalClient, ttl time.Duration) *queue.Queue`
  - `(*Queue).Enqueue(ctx, jobType string, payload any) (id string, err error)`
  - `(*Queue).Get(ctx, id string) (queue.Status, bool, error)` — `false` jika hash tidak ada
  - `httpapi.JobQueue interface { Enqueue(ctx context.Context, jobType string, payload any) (string, error); Get(ctx context.Context, id string) (queue.Status, bool, error) }`
  - Rute: `POST /api/jobs/ping` → 202 `{"id": "..."}`; `GET /api/jobs/{id}` → 200 `queue.Status` atau 404 `job_not_found`.

- [ ] **Step 1: Test gagal** (pakai `github.com/alicebob/miniredis/v2`)
  - `TestEnqueue_WritesStatusAndMessage`: `Enqueue(ctx,"ping",map[string]any{})` → hash `ml:job:{id}` punya `status=queued`, `progress=0`, `attempts=0`, `type=ping`, TTL > 0; `XRANGE ml:jobs` berisi 1 pesan dengan field `id`, `type=ping`, `payload="{}"`.
  - `TestEnqueue_GroupIdempotent`: dua kali `Enqueue` tanpa error (BUSYGROUP diabaikan).
  - `TestGet_Missing`: `Get(ctx,"nope")` → `ok == false`, `err == nil`.
  - `jobs_test.go` dengan fake `JobQueue`: POST ping → 202 + id; GET id dikenal → 200 dan JSON `status`; GET id tak dikenal → 404 `{"error":{"code":"job_not_found",...}}`; fake Enqueue error → 500 `{"error":{"code":"queue_unavailable",...}}`.
- [ ] **Step 2: Run** `go test ./...` → FAIL.
- [ ] **Step 3: Implementasi** — `Enqueue`: UUID (`github.com/google/uuid`), `XGROUP CREATE ml:jobs ml-workers $ MKSTREAM` (abaikan BUSYGROUP), lalu dalam pipeline `HSET` status + `EXPIRE` ttl, **sesudahnya** `XADD` (status harus ada sebelum worker bisa membaca pesan). `created_at`/`updated_at` = `time.Now().UTC().Format(time.RFC3339)`.
- [ ] **Step 4: Run** `go test ./...` → PASS.
- [ ] **Step 5: Wire** di `main.go`: `Deps.Jobs = queue.New(rdb, cfg.JobStatusTTL)`.
- [ ] **Step 6: Verifikasi** — `curl -s -XPOST localhost:8080/api/jobs/ping` → `{"id":...}`; `curl -s localhost:8080/api/jobs/<id>` → `"status":"queued"`.
- [ ] **Step 7: Commit** — `feat(backend): redis streams job queue and job endpoints`

---

### Task 4: ML — proyek uv, config, FastAPI

**Files:**
- Create: `ml/pyproject.toml`, `ml/.python-version` (`3.13`), `ml/src/ml/__init__.py`, `ml/src/ml/config.py`, `ml/src/ml/api.py`
- Test: `ml/tests/test_api.py`
- Modify: `Makefile`

**Interfaces:**
- Produces:
  - `ml.config.Settings` (pydantic-settings, baca env, abaikan var lain): `redis_url: str`, `s3_endpoint: str`, `s3_region: str = "us-east-1"`, `s3_access_key: str`, `s3_secret_key: str`, `s3_bucket_models: str = "models"`, `job_status_ttl_seconds: int = 604800`, `job_claim_idle_seconds: int = 300`, `job_max_attempts: int = 3`; `get_settings() -> Settings` (cache).
  - `ml.api.app: FastAPI` dengan `GET /health` → `{"status": "ok"}`.

- [ ] **Step 1:** `uv init --package --name ml ml` (layout `src/ml`), `uv add fastapi "uvicorn[standard]" redis boto3 pydantic-settings scikit-learn pandas`, `uv add --dev pytest ruff fakeredis httpx`. Ruff: `line-length = 100`, `select = ["E","F","I","UP","B"]`.
- [ ] **Step 2: Test gagal** `test_health_ok`: `TestClient(app).get("/health")` → 200, `{"status": "ok"}`.
- [ ] **Step 3: Run** `cd ml && uv run pytest` → FAIL.
- [ ] **Step 4: Implementasi** `config.py`, `api.py`.
- [ ] **Step 5: Run** `uv run pytest && uv run ruff check . && uv run ruff format --check .` → PASS.
- [ ] **Step 6: Makefile** — `dev-ml-api`: `cd ml && set -a && . ../.env && set +a && uv run uvicorn ml.api:app --reload --port 8000`. Verifikasi: jalankan, lalu `curl localhost:8080/api/health` → `ml_api: "ok"`, status 200.
- [ ] **Step 7: Commit** — `feat(ml): uv project with fastapi health endpoint`

---

### Task 5: ML — worker Redis Streams

**Files:**
- Create: `ml/src/ml/worker.py`, `ml/src/ml/storage.py`, `ml/src/ml/jobs.py`
- Test: `ml/tests/test_worker.py`
- Modify: `Makefile`

**Interfaces:**
- Consumes: `ml.config.Settings` (Task 4); kontrak antrean dari Global Constraints (sama persis dengan Task 3).
- Produces:
  - `ml.storage.Storage` (Protocol): `put_object(bucket: str, key: str, body: bytes) -> None`; `ml.storage.S3Storage(settings)` implementasi boto3 (`endpoint_url`, path-style addressing).
  - `ml.jobs.JobContext` (dataclass): `job_id: str`, `storage: Storage`, `settings: Settings`, `progress: Callable[[int, str], None]`.
  - `ml.jobs.HANDLERS: dict[str, Callable[[JobContext, dict], None]]` dengan `"ping"`: progres 25/50/75 (pesan bebas), `put_object(settings.s3_bucket_models, f"ping/{job_id}.txt", b"pong")`.
  - `ml.worker.STREAM = "ml:jobs"`, `ml.worker.GROUP = "ml-workers"`
  - `ml.worker.ensure_group(r: redis.Redis) -> None`
  - `ml.worker.process_message(r, storage, settings, msg_id: str, fields: dict[str, str]) -> None`
  - `ml.worker.run(r, storage, settings, consumer: str, stop: threading.Event) -> None`; `python -m ml.worker` memanggilnya dengan consumer = hostname, berhenti pada SIGTERM/SIGINT.

`process_message` (urutan yang dikunci):
1. `attempts = HINCRBY ml:job:{id} attempts 1`.
2. Jika `attempts > job_max_attempts` → `failed`, message `"max attempts exceeded"`, `XACK`, selesai.
3. Jika `type` tidak ada / tidak ada di `HANDLERS` → `failed`, message `"unknown job type: <type>"`, `XACK`.
4. Parse `payload` (JSON); gagal → `failed`, message `"invalid payload"`, `XACK`.
5. `running`, progress 0 → jalankan handler → `done`, progress 100. Exception handler → `failed`, message = `str(exc)`. Lalu `XACK`.
Setiap update menulis `updated_at` dan memperbarui TTL. Jika `id` tidak ada di field pesan → log + `XACK` saja.

`run`: `ensure_group`; loop sampai `stop`: `XAUTOCLAIM` (min-idle = `job_claim_idle_seconds*1000`, count 10) → proses hasilnya; `XREADGROUP` `>` count 1 block 5000 → proses. Exception koneksi Redis → log, tidur 1 detik, lanjut.

- [ ] **Step 1: Test gagal** (`fakeredis.FakeRedis(decode_responses=True)`, `FakeStorage` mencatat panggilan; helper `enqueue(r, type, payload)` menulis hash + XADD seperti Go)
  - `test_ping_job_done`: status `done`, `progress == "100"`, `attempts == "1"`, storage menerima `("models", "ping/<id>.txt", b"pong")`, `XPENDING` kosong.
  - `test_unknown_type_failed`: type `"nope"` → `failed`, message mengandung `"nope"`, di-ack.
  - `test_invalid_payload_failed`: payload `"{not json"` → `failed`, `"invalid payload"`, di-ack.
  - `test_missing_type_failed`: field `type` tidak ada → `failed`, di-ack.
  - `test_max_attempts_failed`: set `attempts=3` lebih dulu (max 3) → `failed`, `"max attempts exceeded"`, handler tidak dipanggil.
  - `test_handler_exception_failed`: handler ping diganti yang raise `RuntimeError("boom")` (monkeypatch `HANDLERS`) → `failed`, message `"boom"`, di-ack.
  - `test_stale_pending_reclaimed`: baca pesan via `XREADGROUP` sebagai consumer `dead` tanpa ack; `job_claim_idle_seconds=0`; jalankan `run` satu iterasi sebagai `alive` (stop diset dari FakeStorage/handler) → status `done`, `attempts == "1"`.
- [ ] **Step 2: Run** `uv run pytest` → FAIL.
- [ ] **Step 3: Implementasi** `storage.py`, `jobs.py`, `worker.py`.
- [ ] **Step 4: Run** `uv run pytest && uv run ruff check .` → PASS. Jika fakeredis tidak mendukung `XAUTOCLAIM`, tandai `test_stale_pending_reclaimed` dengan `pytest.mark.integration` dan jalankan terhadap Redis asli (`REDIS_URL` dari `.env`); catat di laporan.
- [ ] **Step 5: Makefile** `dev-ml-worker`: `cd ml && set -a && . ../.env && set +a && uv run python -m ml.worker`.
- [ ] **Step 6: Verifikasi end-to-end** (infra + `dev-be` + `dev-ml-worker` jalan): POST `/api/jobs/ping`, polling GET → berakhir `"status":"done","progress":100`. `docker compose exec seaweedfs weed shell` tidak wajib; cukup GET status `done` (handler sudah menulis ke storage).
- [ ] **Step 7: Commit** — `feat(ml): redis streams worker with ping job and crash recovery`

---

### Task 6: Frontend — SvelteKit SPA dan halaman uji

**Files:**
- Create: `frontend/` (scaffold), `frontend/src/lib/api.ts`, `frontend/src/lib/components/{HealthPanel,JobDemo,MapDemo,BarChartDemo,WordCloudDemo}.svelte`, `frontend/src/routes/+layout.ts`, `frontend/src/routes/+page.svelte`
- Modify: `frontend/vite.config.ts`, `frontend/svelte.config.js`, `frontend/src/app.css`, `Makefile`
- Test: `frontend/src/lib/api.test.ts`

**Interfaces:**
- Consumes: endpoint Task 2–3 (`/api/health`, `/api/jobs/ping`, `/api/jobs/{id}`) dan bentuk `queue.Status`.
- Produces (`src/lib/api.ts`):
  - `type Health = { status: 'ok' | 'degraded'; checks: Record<string, string> }`
  - `type JobStatus = { id; type; status: 'queued'|'running'|'done'|'failed'; progress: number; message; attempts: number; created_at; updated_at }`
  - `class ApiError extends Error { status: number; code: string }`
  - `getHealth(): Promise<Health>` — 503 **bukan** error (body tetap dikembalikan).
  - `enqueuePing(): Promise<{ id: string }>`; `getJob(id: string): Promise<JobStatus>`.
  - Respons non-JSON (mis. 502 HTML dari nginx) → `ApiError` dengan `code: 'bad_response'`.

- [ ] **Step 1: Scaffold** — `bun x sv create frontend` (template minimal, TypeScript, add-on: tailwindcss, vitest). Pastikan Tailwind v4 via `@tailwindcss/vite` dan `src/app.css` berisi `@import "tailwindcss";`. `bun add -d @sveltejs/adapter-static`; `bun add leaflet @geoman-io/leaflet-geoman-free chart.js chartjs-chart-wordcloud`; `bun add -d @types/leaflet`.
- [ ] **Step 2: SPA** — `svelte.config.js` pakai `adapter-static({ fallback: 'index.html' })`; `+layout.ts`: `export const ssr = false; export const prerender = false;`. `vite.config.ts`: `server.proxy['/api'] = 'http://localhost:8080'`.
- [ ] **Step 3: Test gagal** `api.test.ts` (mock `globalThis.fetch`):
  - `getHealth` dengan 503 + body degraded → resolve `{status:'degraded', ...}`.
  - `getJob` dengan 404 `{"error":{"code":"job_not_found","message":"..."}}` → reject `ApiError` `status 404`, `code 'job_not_found'`.
  - `enqueuePing` dengan 502 body HTML → reject `ApiError` `code 'bad_response'`.
- [ ] **Step 4: Run** `cd frontend && bun run test` → FAIL; implementasi `api.ts`; run → PASS.
- [ ] **Step 5: Komponen halaman uji** (UI fungsional sederhana dengan kelas Tailwind; bukan desain mockup):
  - `HealthPanel`: panggil `getHealth` saat mount, daftar check dengan tanda ok/gagal; error jaringan ditampilkan sebagai teks.
  - `JobDemo`: tombol "Kirim job ping" → `enqueuePing`, polling `getJob` tiap 500 ms sampai `done|failed`, tampilkan status + progress bar.
  - `MapDemo`: `onMount` → import `leaflet` + `@geoman-io/leaflet-geoman-free` (dan CSS keduanya), peta center `[-6.2, 106.8]` zoom 10, tile OSM dengan atribusi, `map.pm.addControls({ position: 'topleft' })`; `map.remove()` saat destroy. Tinggi container 320px.
  - `BarChartDemo`: Chart.js bar, data dummy 3 bar.
  - `WordCloudDemo`: `WordCloudController` + `WordElement` dari `chartjs-chart-wordcloud`, ~10 kata dummy.
  - `+page.svelte`: susun kelima komponen.
- [ ] **Step 6: Verifikasi** — `bun run check` (svelte-check 0 error) dan `bun run build` sukses. Makefile `dev-fe`: `cd frontend && bun run dev`. Dengan infra + backend + ml-api + worker jalan, buka `http://localhost:5173`: health semua ok, job ping sampai done, peta + toolbar Geoman, bar chart, word cloud tampil; console bebas error.
- [ ] **Step 7: Commit** — `feat(frontend): sveltekit spa with tailwind v4 and integration test page`

---

### Task 7: Dockerfile, full-stack compose, lint/test, AGENTS.md

**Files:**
- Create: `docker/backend/{compose.yaml,Dockerfile}`, `docker/ml/{compose.yaml,Dockerfile}`, `docker/frontend/{compose.yaml,Dockerfile,nginx.conf}`, `backend/.dockerignore`, `ml/.dockerignore`, `frontend/.dockerignore` (dockerignore harus di root build context)
- Modify: `docker-compose.yaml` (tambah 3 include), `Makefile`, `AGENTS.md`

**Interfaces:**
- Consumes: semua task sebelumnya; `api healthcheck` subcommand (Task 2).

- [ ] **Step 1: `docker/backend/Dockerfile`** — `golang:1.27-alpine` build `CGO_ENABLED=0 go build -o /api ./cmd/api` → `gcr.io/distroless/static-debian12:nonroot`; `ENTRYPOINT ["/api"]`.
- [ ] **Step 2: `docker/ml/Dockerfile`** — base `ghcr.io/astral-sh/uv:python3.13-bookworm-slim`; `uv sync --locked --no-dev` (layer dependensi dulu, lalu source); `ENV PATH=/app/.venv/bin:$PATH`; default `CMD ["uvicorn","ml.api:app","--host","0.0.0.0","--port","8000"]`.
- [ ] **Step 3: `docker/frontend/Dockerfile` + `docker/frontend/nginx.conf`** (nginx.conf di-`COPY` lewat `additional_contexts` bernama `docker` → `.`, karena berada di luar context `frontend/`) — `oven/bun:1` → `bun install --frozen-lockfile && bun run build` → `nginx:alpine` menyalin `build/`; nginx `listen 80`, `try_files $uri $uri/ /index.html`, `location /api/ { proxy_pass http://backend:8080; }`.
- [ ] **Step 4: Compose** — `docker/backend/compose.yaml`, `docker/ml/compose.yaml` (dua layanan, satu image), `docker/frontend/compose.yaml`, lalu tambahkan ketiganya ke `include:` root:
  - `ml-api` (build `./ml`, port `127.0.0.1:8000:8000`, healthcheck `python -c "import urllib.request;urllib.request.urlopen('http://localhost:8000/health')"`, depends_on redis+seaweedfs healthy).
  - `ml-worker` (image sama, `command: ["python","-m","ml.worker"]`, depends_on redis+seaweedfs healthy).
  - `backend` (port `127.0.0.1:8080:8080`, healthcheck `["CMD","/api","healthcheck"]`, depends_on postgres, redis, seaweedfs, ml-api healthy).
  - `frontend` (port `127.0.0.1:3000:80`, depends_on backend healthy).
  - Di layanan aplikasi, `environment:` menimpa `DATABASE_URL` (host `postgres`), `REDIS_URL` (`redis`), `S3_ENDPOINT` (`http://seaweedfs:8333`), `ML_API_URL` (`http://ml-api:8000`).
- [ ] **Step 5: Makefile** — `up` (`docker compose up -d --build`), `lint` (`cd backend && gofmt -l . | (! grep .) && go vet ./...`; `cd ml && uv run ruff check . && uv run ruff format --check .`; `cd frontend && bun run check`), `test` (`cd backend && go test ./...`; `cd ml && uv run pytest`; `cd frontend && bun run test`).
- [ ] **Step 6: `AGENTS.md`** — ringkas: arsitektur (diagram dari spec), struktur folder, dua mode menjalankan beserta target Makefile, konvensi (error envelope, migrasi goose, kontrak antrean, jenis job snake_case), port.
- [ ] **Step 7: Verifikasi full stack**

Run: `make down && make up && docker compose ps`
Expected: ketujuh layanan running; semua yang punya healthcheck `healthy`.

Run: `curl -s localhost:3000/api/health`
Expected: 200, keempat check `"ok"`.

Run: `docker compose restart backend && curl -s localhost:3000/api/health`
Expected: tetap 200 (EnsureBuckets idempoten).

Buka `http://localhost:3000`: job ping sampai `done`; peta + Geoman, bar chart, word cloud tampil.

Run: `make lint && make test`
Expected: semua lulus.

- [ ] **Step 8: Commit** — `chore: dockerfiles, full-stack compose, lint/test targets, AGENTS.md`
