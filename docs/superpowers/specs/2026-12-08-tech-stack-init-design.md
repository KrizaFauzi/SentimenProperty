# Desain: Inisialisasi Tech Stack — Sentimen Properti

Tanggal: 2026-12-08

## Maksud

Aplikasi analisis sentimen untuk perusahaan properti: memetakan sentimen
publik per daerah (kabupaten/kota) agar perusahaan bisa mengelola properti
di daerah tersebut. Mockup UI ada di `UI/` (Ringkasan, Peta Daerah,
Training, Model & Dataset, Landing; terang & gelap).

Dokumen ini **hanya** mencakup inisialisasi teknis: kerangka monorepo di
mana setiap layanan jalan, saling terhubung, dan terbukti terhubung lewat
endpoint/halaman uji. Fitur bisnis sudah direncanakan di tempat lain dan
**tidak** dikerjakan di sini.

## Tujuan

- Semua layanan bisa dijalankan dengan satu perintah `docker compose up`.
- Setiap jalur komunikasi terbukti jalan end-to-end:
  browser → Go → PostgreSQL / Redis / SeaweedFS / ML API, dan
  Go → Redis Streams → Python worker → status kembali ke Go.
- Semua dependensi yang disebut user terpasang dan terbukti bisa dirender
  (Leaflet + Geoman, Chart.js + wordcloud, Tailwind v4).
- Alur dev lokal yang nyaman (hot reload) untuk frontend, backend, dan ML.

## Bukan tujuan

- Fitur bisnis: halaman sesuai mockup, tabel domain (teks, daerah, aspek,
  dataset, model), preprocessing bahasa Indonesia, training sungguhan.
- Autentikasi/otorisasi.
- CI/CD, deployment production, TLS.
- Design system / token warna dari mockup, dark mode.

## Anti-tujuan

- Menambahkan logika bisnis "sekalian" ke kerangka. Kerangka harus netral
  agar rencana bisnis di tempat lain bisa langsung dibangun di atasnya.
- Browser mengakses Python, Redis, PostgreSQL, atau SeaweedFS secara langsung.

## Batasan (keputusan user)

| Lapisan | Pilihan |
|---|---|
| Frontend | Svelte, Tailwind CSS **v4 saja**, package manager **bun** |
| Peta | Leaflet + Geoman |
| Grafik | Chart.js + plugin wordcloud |
| Backend | Go |
| ML | Python, package manager **uv** |
| Database | PostgreSQL via Docker |
| Object storage | **SeaweedFS** (S3 API) |
| Antrean job | Redis |
| Container | Docker (Compose) |

Versi tool lokal: Go 1.27, bun 1.4, uv 0.12, Docker Compose 5.7.

## Pendekatan

1. **Go sebagai satu-satunya pintu masuk, Python dipanggil via HTTP** —
   sederhana, tapi training yang lama tidak punya tempat yang baik.
2. **Frontend memanggil Go dan Python langsung** — dua API publik, auth &
   CORS dua kali, model terekspos. Ditolak.
3. **Seperti (1) + antrean job Redis untuk pekerjaan berat** — **dipilih
   user.** Go tetap satu-satunya pintu masuk; permintaan cepat (mis.
   pratinjau preprocessing) lewat HTTP ke FastAPI; pekerjaan lama (training)
   lewat Redis Streams ke worker Python.

## Arsitektur

```
Browser ─► frontend (SPA statis) ─/api─► backend (Go)
                                            ├─► postgres (PostGIS)
                                            ├─► seaweedfs (S3)  ◄── ml-worker / ml-api
                                            ├─► redis (Streams + status job) ◄── ml-worker
                                            └─HTTP─► ml-api (FastAPI, internal)
```

Layanan Compose: `frontend`, `backend`, `ml-api`, `ml-worker`, `postgres`,
`redis`, `seaweedfs`.

**Dua mode menjalankan** *(keputusan Claude)*:

- **Full stack:** `docker compose up --build` menjalankan ketujuh layanan
  dari image production-like (tanpa hot reload, tanpa bind mount).
- **Dev harian:** `make dev-infra` = `docker compose up postgres redis seaweedfs`;
  backend, ml-api, ml-worker, dan frontend dijalankan **native di host**
  dengan hot reload (`air`, `uvicorn --reload`, `bun dev`).

**Docker dipecah per image** *(keputusan user)*: setiap image punya folder
sendiri di `docker/<image>/` berisi `compose.yaml`-nya (plus Dockerfile dan
file pendukung bila image dibangun sendiri). `docker-compose.yaml` di root
hanya berisi `include:` ke semua file itu, sehingga seluruh stack tetap
jalan dengan satu `docker compose up`. Tanpa override/profiles. Semua port di
tabel bawah di-publish ke `127.0.0.1` agar mode dev native bisa menjangkau
infra. `.env.example` memakai hostname `localhost` (untuk mode native);
di compose, hostname antarlayanan (`postgres`, `redis`, `seaweedfs`,
`ml-api`, `backend`) di-set lewat blok `environment:` yang menimpa `.env`.

## Struktur repo

```
/
├── docker-compose.yaml   # hanya include: docker/*/compose.yaml
├── docker/
│   ├── postgres/compose.yaml
│   ├── redis/compose.yaml
│   ├── seaweedfs/{compose.yaml, entrypoint.sh}
│   ├── backend/{compose.yaml, Dockerfile}
│   ├── ml/{compose.yaml, Dockerfile}          # ml-api + ml-worker, satu image
│   └── frontend/{compose.yaml, Dockerfile, nginx.conf}
├── .env.example          # semua variabel, nilai dev default
├── .gitignore
├── Makefile              # target: up, down, dev-infra, dev-fe, dev-be, dev-ml-api, dev-ml-worker, lint, test
├── AGENTS.md             # diisi: cara menjalankan, struktur, konvensi
├── frontend/
├── backend/
└── ml/
```

## Frontend (`frontend/`)

- SvelteKit + Svelte 5 + TypeScript, dibuat dengan `bun x sv create`.
- Mode SPA: `@sveltejs/adapter-static` dengan `fallback: 'index.html'`,
  `ssr = false` di root layout (Leaflet butuh `window`).
- Tailwind v4 via `@tailwindcss/vite`; `@import "tailwindcss";` di CSS
  utama. Tidak ada `tailwind.config.js`.
- Dependensi: `leaflet`, `@geoman-io/leaflet-geoman-free`, `chart.js`,
  `chartjs-chart-wordcloud`, beserta tipe TS yang diperlukan.
- Dev: Vite proxy `/api` → `http://localhost:8080`.
- Production image: multi-stage (bun build → nginx), nginx menyajikan SPA
  dan mem-proxy `/api` ke `backend:8080`.
- **Halaman uji `/`** (bukan halaman bisnis, akan dibuang/diganti):
  - status `GET /api/health` per dependensi;
  - tombol "Kirim job ping" → `POST /api/jobs/ping`, lalu polling
    `GET /api/jobs/{id}` sampai selesai dan menampilkan progres;
  - peta Leaflet kecil (tile OSM) dengan toolbar Geoman aktif;
  - satu bar chart Chart.js dan satu word cloud dengan data dummy;
  - beberapa kelas Tailwind sebagai bukti v4 aktif.

## Backend (`backend/`)

- Module: `github.com/KrizaFauzi/sentimen-property/backend`.
- HTTP: `net/http` standar (routing pola Go ≥1.22), tanpa framework.
- Layout:
  ```
  cmd/api/main.go
  internal/config     # baca env
  internal/db         # pgxpool + migrasi goose (embedded, jalan saat start)
  internal/storage    # aws-sdk-go-v2 S3 ke SeaweedFS; pastikan bucket ada saat start
  internal/queue      # go-redis v9: XADD job, baca status
  internal/mlclient   # klien HTTP ke ml-api
  internal/httpapi    # handler + router
  migrations/         # 0001: CREATE EXTENSION IF NOT EXISTS postgis;
  ```
- Library: `pgx/v5`, `pressly/goose/v3`, `aws-sdk-go-v2/service/s3`,
  `redis/go-redis/v9`, `log/slog` untuk logging.
- Endpoint:
  - `GET /api/health` → `{status, checks: {postgres, redis, storage, ml_api}}`,
    200 jika semua ok, 503 jika ada yang gagal.
  - `POST /api/jobs/ping` → enqueue job tipe `ping`, balas `{id}` (202).
  - `GET /api/jobs/{id}` → isi status job dari Redis, 404 jika tidak ada.
- Dev: hot reload dengan `air` (dipasang sebagai `go tool`).
- Image: multi-stage → distroless/static.

## ML (`ml/`)

- Proyek uv, Python 3.13 (`.python-version`), layout `src/ml/`.
- Dependensi: `fastapi`, `uvicorn[standard]`, `redis`, `boto3`,
  `pydantic-settings`, `scikit-learn`, `pandas`. Dev: `ruff`, `pytest`.
- `ml.api`: FastAPI, `GET /health` → `{status: "ok"}`.
- `ml.worker`: loop consumer Redis Streams (lihat kontrak), menangani tipe
  `ping`: set `running`, progres 0→100 dalam beberapa langkah,
  menulis objek kecil `models/ping/{id}.txt` ke SeaweedFS (bukti akses
  storage), lalu `done`. Tipe tak dikenal → `failed`.
- Satu image, dua command: `uvicorn ml.api:app` dan `python -m ml.worker`.

## Kontrak antrean (Go ↔ Python)

- Stream: `ml:jobs`, consumer group: `ml-workers` (dibuat idempoten oleh
  worker saat start dan oleh Go saat enqueue, `MKSTREAM`).
- Field pesan: `id` (UUID), `type` (string), `payload` (string JSON).
- Status: hash `ml:job:{id}` dengan field `type`, `status`
  (`queued|running|done|failed`), `progress` (0–100), `message`,
  `attempts`, `created_at`, `updated_at` (RFC3339). Go menulis `queued`
  saat enqueue; worker memperbarui; TTL 7 hari.
- Worker melakukan `XACK` setelah job selesai/gagal.
- **Pemulihan crash** *(keputusan Claude)*: saat start dan secara berkala,
  worker memakai `XAUTOCLAIM` untuk mengambil pesan yang pending lebih dari
  `JOB_CLAIM_IDLE` (default 5 menit) di consumer lain. Setiap kali job
  diambil, `attempts` naik. Jika `attempts` > `JOB_MAX_ATTEMPTS`
  (default 3), job ditandai `failed` dan di-`XACK`. Pembatalan job tidak
  termasuk cakupan ini.
- Tes worker mencakup: `ping` sukses, tipe tak dikenal → `failed`,
  dan job yang melewati batas percobaan → `failed`.

## Infra

- `postgres`: image `postgis/postgis:17-3.5`, volume persisten.
- `redis`: `redis:8-alpine`, `--appendonly yes`, volume persisten.
- `seaweedfs`: `chrislusf/seaweedfs`, `server -s3` dengan file konfigurasi
  identitas S3 (access/secret key dari env), volume persisten.
  Bucket awal: `datasets`, `models` (dibuat backend saat start).
- Healthcheck di setiap layanan; `depends_on: condition: service_healthy`.

## Port dev

| Layanan | Port host |
|---|---|
| frontend (vite dev) | 5173 |
| frontend (nginx, compose) | 3000 |
| backend | 8080 |
| ml-api | 8000 |
| postgres | 5432 |
| redis | 6379 |
| seaweedfs S3 | 8333 |

## Verifikasi selesai

- `docker compose up --build` → semua healthy; `curl :3000/api/health`
  mengembalikan semua `ok`.
- Halaman uji di `:3000`: job ping berjalan sampai `done`, peta + toolbar
  Geoman tampil, bar chart dan word cloud tampil.
- `make lint` (gofmt/go vet, ruff, svelte-check) dan `make test` lulus;
  tes minimal: handler health Go (dependensi di-mock), tes FastAPI
  `/health`, tes worker untuk tipe `ping` dan tipe tak dikenal.

## Konvensi *(keputusan Claude; rencana bisnis tidak menetapkan apa pun)*

- Respons sukses API: JSON langsung tanpa envelope. Error:
  `{"error": {"code": "snake_case", "message": "..."}}` dengan status HTTP
  yang sesuai.
- Migrasi goose bernomor urut (`00001_enable_postgis.sql`), format SQL.
- Jenis job: string `snake_case` (mis. `ping`, nanti `train_model`).
- Package Go baru masuk di bawah `internal/`, satu package per tanggung jawab.

## Diserahkan ke builder

- Versi persis dependensi (pakai versi stabil terbaru saat dibuat).
- Detail Dockerfile, isi Makefile, konfigurasi linter/formatter.
- Nama variabel env (asal konsisten dan tercantum di `.env.example`).
