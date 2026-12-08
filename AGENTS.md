# AGENTS.md — Sentimen Properti

Analisis sentimen untuk perusahaan properti, dipetakan per daerah (kabupaten/kota).
Status saat ini: **kerangka teknis saja**. `/health_info` adalah halaman cek kesehatan &
integrasi (status layanan, job ping, peta, grafik); `/` masih placeholder untuk fitur bisnis. Mockup UI ada di `UI/`.

Desain & rencana: `docs/superpowers/specs/2026-12-08-tech-stack-init-design.md`,
`docs/superpowers/plans/2026-12-08-tech-stack-init.md`.

## Arsitektur

```
Browser ─► frontend (SPA statis, nginx) ─/api─► backend (Go)
                                                 ├─► postgres (PostGIS)
                                                 ├─► seaweedfs (S3)  ◄── ml-worker / ml-api
                                                 ├─► redis (Streams + status job) ◄── ml-worker
                                                 └─HTTP─► ml-api (FastAPI, internal)
```

- Go adalah **satu-satunya** pintu masuk dari browser. Browser tidak boleh
  mengakses Python, Redis, PostgreSQL, atau SeaweedFS langsung.
- Permintaan cepat ke ML: HTTP Go → `ml-api`. Pekerjaan berat (training):
  antrean Redis Streams → `ml-worker`.
- File (dataset CSV, model) di SeaweedFS lewat API S3; bucket `datasets`, `models`.

## Struktur

```
docker-compose.yaml   # hanya include: docker/*/compose.yaml
docker/<image>/       # compose.yaml (+ Dockerfile, file pendukung) per image
backend/              # Go: cmd/api, internal/{config,db,storage,queue,mlclient,httpapi}
ml/                   # Python (uv): src/ml/{api,worker,jobs,storage,config}.py
frontend/             # SvelteKit SPA (bun), Tailwind v4, Leaflet+Geoman, Chart.js+wordcloud
```

## Menjalankan

```bash
cp .env.example .env          # sekali saja
make up                       # full stack: 7 container → http://localhost:3000
make down
make logs                     # ikuti log semua container; make logs S="backend ml-worker"
```

Dev harian (infra di Docker, aplikasi native dengan hot reload), tiap baris di terminal sendiri:

```bash
make dev-infra                # postgres, redis, seaweedfs
make dev-be                   # Go + air          → :8080
make dev-ml-api               # FastAPI --reload  → :8000
make dev-ml-worker            # worker antrean
make dev-fe                   # Vite              → :5173 (proxy /api → :8080)
```

Cek: `make lint`, `make test`. Integration test storage (butuh `make dev-infra`):
`cd backend && set -a && . ../.env && set +a && go test -tags integration ./internal/storage/`.

## Port host (semua bind 127.0.0.1, bisa diubah lewat `*_HOST_PORT` di `.env`)

| Layanan | Port |
|---|---|
| frontend (nginx) | 3000 |
| frontend (vite dev) | 5173 |
| backend | 8080 |
| ml-api | 8000 |
| postgres | 5432 |
| redis | 6379 |
| seaweedfs S3 | 8333 |

Jika `S3_HOST_PORT` diubah, sesuaikan juga `S3_ENDPOINT` untuk mode native.

## Konvensi

- **Error API**: `{"error": {"code": "snake_case", "message": "..."}}` dengan status
  HTTP yang sesuai; respons sukses JSON tanpa envelope.
- **Health** (`GET /api/health`): check gagal dilaporkan sebagai `"unavailable"`;
  detail error hanya di log (jangan bocorkan host/IP internal).
- **Migrasi**: goose, SQL, bernomor urut di `backend/internal/db/migrations/`
  (`00001_enable_postgis.sql`, …); jalan otomatis saat backend start.
- **Package Go** baru di bawah `backend/internal/`, satu package per tanggung jawab.
- **Jenis job**: string `snake_case` (`ping`, nanti mis. `train_model`). Handler
  Python didaftarkan di `ml/src/ml/jobs.py` → `HANDLERS`.
- **Import frontend**: alias `#lib/...` dengan ekstensi `.js` untuk modul TS
  (mis. `#lib/api.js`).

### Kontrak antrean (Go ↔ Python) — ubah di kedua sisi sekaligus

- Stream `ml:jobs`, consumer group `ml-workers`.
- Field pesan: `id` (UUID), `type`, `payload` (string JSON).
- Status di hash `ml:job:{id}`: `type`, `status` (`queued|running|done|failed`),
  `progress` (0–100), `message`, `attempts`, `created_at`, `updated_at` (RFC3339 UTC).
  TTL `JOB_STATUS_TTL_SECONDS` (default 7 hari).
- Go menulis status `queued` **sebelum** `XADD`. Worker `XACK` setelah `done`/`failed`.
- Worker mengklaim ulang pesan pending > `JOB_CLAIM_IDLE_SECONDS` (default 300);
  lebih dari `JOB_MAX_ATTEMPTS` (default 3) → `failed`.
- Implementasi: `backend/internal/queue/queue.go`, `ml/src/ml/worker.py`.

## Belum ada (sengaja)

Autentikasi, rate limiting, tabel domain, halaman sesuai mockup, CI/CD, deploy
production. **Tambahkan auth + rate limiting sebelum mengekspos job sungguhan**
(saat ini siapa pun yang menjangkau backend bisa mengirim job `ping`).
