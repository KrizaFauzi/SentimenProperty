# Arsitektur — Sentimen Properti

> Dokumen hidup. Perbarui setiap kali ada layanan, kontrak, atau keputusan
> arsitektur baru. Latar belakang lengkap ada di
> [`docs/superpowers/specs/2026-12-08-tech-stack-init-design.md`](docs/superpowers/specs/2026-12-08-tech-stack-init-design.md).

## 1. Ringkasan

Aplikasi ini menganalisis sentimen publik terhadap properti dan memetakannya per
daerah. Tujuannya membantu perusahaan properti memutuskan
langkah di tiap daerah.

**Status (2026-12-08): baru kerangka teknis.** Semua layanan sudah berjalan dan
terbukti saling terhubung, tetapi fitur bisnisnya belum ada.

| Halaman | Isi |
|---|---|
| `/` | Landing page (data contoh, tanpa backend). Kode di `frontend/src/lib/features/landing/` |
| `/health_info` | Cek kesehatan & integrasi: status layanan, job `ping`, peta, grafik |

## 2. Gambaran sistem

```
  publik              │  internal (tidak boleh dijangkau browser)
                      │
 Browser              │
    │                 │
    ▼                 │
 frontend ──/api──►  backend (Go) ──┬──► postgres (PostGIS)   data domain & spasial
 (nginx, SPA)         │             ├──► seaweedfs (S3)       file: dataset, model
                      │             ├──► redis                antrean + status job
                      │             └──► ml-api (FastAPI)     ML cepat (HTTP)
                      │                     │
                      │                     └──► seaweedfs    baca model
                      │
                      │  ml-worker (Python) ◄── redis         ambil job, tulis status
                      │       └──► seaweedfs                  baca dataset, simpan model
```

Ada tujuh layanan, masing-masing satu container:

| Layanan | Tanggung jawab | Teknologi |
|---|---|---|
| `frontend` | Antarmuka pengguna: peta, grafik, formulir | SvelteKit (SPA), Tailwind v4, Leaflet + Geoman, Chart.js + wordcloud, Motion (semua animasi); disajikan nginx |
| `backend` | **Satu-satunya API publik.** Validasi, orkestrasi, akses data | Go (`net/http`), pgx, goose, go-redis, aws-sdk-go-v2 |
| `ml-api` | Permintaan ML yang cepat (detik), mis. prediksi/pratinjau | Python, FastAPI, scikit-learn, pandas |
| `ml-worker` | Pekerjaan ML yang lama (menit+), mis. training | Python, konsumen Redis Streams |
| `postgres` | Data domain & geometri daerah | PostgreSQL 17 + PostGIS |
| `redis` | Antrean job (Streams) dan status job (hash) | Redis 8 (AOF aktif) |
| `seaweedfs` | Penyimpanan file lewat API S3; bucket `datasets`, `models` | SeaweedFS |

## 3. Prinsip & keputusan arsitektur

Setiap keputusan di bawah punya alasannya. Kalau alasannya tidak berlaku lagi,
keputusannya boleh ditinjau ulang, tapi catat keputusan barunya di sini.

1. **Go adalah satu-satunya pintu masuk dari browser.**
   Browser tidak pernah menghubungi Python, Redis, PostgreSQL, atau SeaweedFS
   secara langsung.
   *Alasan:* auth, validasi, dan CORS cukup dibuat di satu tempat, dan model ML
   tidak terekspos ke publik.
2. **Dua jalur ke ML, dipilih menurut durasi pekerjaan.**
   - Selesai dalam hitungan detik → HTTP sinkron `backend → ml-api`.
   - Lebih lama (training, proses dataset besar) → antrean `backend → redis → ml-worker`.
     Browser lalu memantau progres lewat `GET /api/jobs/{id}`.
   *Alasan:* request HTTP yang menunggu training berjam-jam akan timeout dan
   tidak tahan restart. Antrean bisa mencoba ulang dan melaporkan progres.
3. **File besar di object storage, bukan di database.**
   Dataset CSV dan artefak model disimpan di SeaweedFS (S3). PostgreSQL hanya
   menyimpan metadata dan key objeknya.
   *Alasan:* database tetap ramping, dan Go maupun Python bisa membaca file
   yang sama lewat API S3 standar.
4. **PostGIS sejak awal.**
   *Alasan:* fitur utamanya memetakan sentimen per daerah, jadi query spasial
   (batas wilayah, titik di dalam poligon) dibutuhkan sejak awal.
5. **Satu image Python, dua proses.** `ml-api` dan `ml-worker` memakai kode
   dan dependensi yang sama, hanya dijalankan dengan perintah berbeda.
   *Alasan:* logika ML (preprocessing, model) tidak perlu diduplikasi.
6. **Kerangka tetap netral.** Jangan menambahkan logika bisnis "sekalian"
   ke kerangka. Fitur bisnis dibangun di atasnya sesuai rencananya sendiri.

## 4. Alur utama

### 4.1 Permintaan biasa

```
Browser ─► nginx ─/api─► backend ─► postgres / seaweedfs / ml-api ─► respons JSON
```

### 4.2 Job berat (contoh: `ping`, nanti `train_model`)

```mermaid
sequenceDiagram
    participant B as Browser
    participant G as backend (Go)
    participant R as redis
    participant W as ml-worker
    participant S as seaweedfs

    B->>G: POST /api/jobs/ping
    G->>R: HSET ml:job:{id} status=queued
    G->>R: XADD ml:jobs {id, type, payload}
    G-->>B: 202 {id}
    W->>R: XREADGROUP ml-workers
    W->>R: HSET status=running, progress=…
    W->>S: tulis hasil (mis. models/…)
    W->>R: HSET status=done
    W->>R: XACK
    loop polling
        B->>G: GET /api/jobs/{id}
        G->>R: HGETALL ml:job:{id}
        G-->>B: {status, progress, message, …}
    end
```

Jika worker mati di tengah jalan, pesannya tetap *pending*. Worker lain akan
mengklaimnya ulang setelah `JOB_CLAIM_IDLE_SECONDS`. Setelah melewati
`JOB_MAX_ATTEMPTS` percobaan, job ditandai `failed`.

## 5. Kontrak

### 5.1 HTTP API (backend)

| Method & path | Fungsi | Respons |
|---|---|---|
| `GET /api/livez` | Proses Go hidup (tanpa cek dependensi) | 200 |
| `GET /api/health` | Cek postgres, redis, storage, ml_api | 200 jika semua `ok`, 503 jika ada yang `unavailable` |
| `POST /api/jobs/ping` | Mengantrekan job `ping` | 202 `{id}` |
| `GET /api/jobs/{id}` | Status job | 200, atau 404 jika tidak ada/kedaluwarsa |

Aturan umum:

- Respons sukses berupa JSON langsung, tanpa envelope.
- Error: `{"error": {"code": "snake_case", "message": "..."}}` dengan status HTTP yang sesuai.
- Health hanya melaporkan `"unavailable"`. Detail error ditulis ke log saja,
  agar host/IP internal tidak bocor.

### 5.2 Antrean job (Go ↔ Python)

> ⚠️ Kontrak ini dipakai dua bahasa. **Ubah di kedua sisi sekaligus:**
> `backend/internal/queue/queue.go` dan `ml/src/ml/worker.py`.

| Hal | Nilai |
|---|---|
| Stream / consumer group | `ml:jobs` / `ml-workers` (dibuat idempoten, `MKSTREAM`) |
| Field pesan | `id` (UUID), `type` (`snake_case`), `payload` (string JSON) |
| Hash status | `ml:job:{id}` → `type`, `status`, `progress` (0–100), `message`, `attempts`, `created_at`, `updated_at` (RFC3339 UTC) |
| Nilai `status` | `queued` → `running` → `done` \| `failed` |
| TTL status | `JOB_STATUS_TTL_SECONDS` (default 7 hari) |
| Klaim ulang | pesan pending > `JOB_CLAIM_IDLE_SECONDS` (default 300) |
| Batas percobaan | > `JOB_MAX_ATTEMPTS` (default 3) → `failed` |

Urutan wajib: Go menulis status `queued` **sebelum** `XADD`, supaya status
sudah ada saat worker mengambil job. Worker `XACK` hanya setelah `done` atau
`failed`.

**Menambah jenis job baru:** pilih nama `snake_case`, daftarkan handler
Python di `ml/src/ml/jobs.py` → `HANDLERS`, lalu buat endpoint Go yang
mengantrekannya.

### 5.3 Penyimpanan

| Tempat | Isi | Aturan |
|---|---|---|
| PostgreSQL | Data domain (belum ada tabelnya) | Migrasi goose SQL bernomor urut di `backend/internal/db/migrations/`, jalan otomatis saat backend start |
| SeaweedFS `datasets` | Dataset mentah/olah (CSV) | Bucket dibuat backend saat start |
| SeaweedFS `models` | Artefak model terlatih | Sama seperti di atas |
| Redis | Antrean & status job | Bersifat sementara (ber-TTL). Jangan simpan data permanen di sini |

## 6. Struktur repo

```
docker-compose.yaml   # hanya berisi include: docker/*/compose.yaml
docker/<image>/       # compose.yaml (+ Dockerfile, file pendukung) per image
backend/              # Go
  cmd/api/            #   entrypoint
  internal/config     #   baca env
  internal/db         #   pgxpool + migrasi goose
  internal/storage    #   klien S3
  internal/queue      #   antrean & status job
  internal/mlclient   #   klien HTTP ke ml-api
  internal/httpapi    #   router + handler
ml/                   # Python (uv): src/ml/{api,worker,jobs,storage,config}.py
frontend/             # SvelteKit SPA (bun); modul bersama di src/lib
docs/superpowers/     # spec & rencana implementasi
```

Konvensi kode:

- **Go:** package baru di `backend/internal/`, satu package untuk satu tanggung jawab.
- **Frontend:** import memakai alias `#lib/...` dengan ekstensi `.js` untuk modul TS (mis. `#lib/api.js`).

## 7. Lingkungan & menjalankan

Ada dua mode:

| Mode | Perintah | Kapan dipakai |
|---|---|---|
| Full stack | `make up` / `make down` / `make restart [S="backend"]` / `make logs [S="backend ml-worker"]` → http://localhost:3000 | Mencoba sistem utuh seperti production |
| Dev harian | `make dev` (semua sekaligus, satu terminal, Ctrl-C untuk berhenti) → http://localhost:5173. Atau satu per satu: `make dev-infra`, lalu `make dev-be` / `dev-ml-api` / `dev-ml-worker` / `dev-fe` | Mengembangkan dengan hot reload |

**Apa yang berjalan di mana:**

| Di Docker | Native di host |
|---|---|
| Semua layanan `make up`, infra (`make dev-infra`), `make dev-ml-api` (`--reload`), `make dev-ml-worker` (`watchfiles`), `make lint`, `make test` | `make dev-be` (Go + air), `make dev-fe` (bun + Vite) |

- **Python tidak dijalankan di host.** Jangan pakai `uv run` atau `.venv` lokal; semua
  perintah ML lewat container `ml-api-dev`, `ml-worker-dev`, atau `ml-tools`.
- Setiap Dockerfile punya target `dev` (dependensi dev) dan `runtime`/production.
  Layanan dev/tools ada di profil compose `dev` dan `tools`, jadi tidak ikut `make up`.
- Source di-mount **read-only** ke container dev/tools, jadi container tidak menulis
  file (cache, `__pycache__`, `.svelte-kit`) ke repo.
- `make dev-ml-api` memakai port 8000 yang sama dengan `ml-api`: jangan dijalankan
  bersamaan dengan `make up` (`make dev` menolak jalan bila stack `make up` aktif).
  `make dev-ml-worker` menjalankan ulang worker otomatis saat file `.py` di `ml/src` berubah.
- `make dev` (`scripts/dev.sh`) memberi label berwarna per proses. Bila satu proses berhenti,
  yang lain ikut dihentikan. Infra tetap jalan setelah Ctrl-C; hentikan dengan `make down`.
- `make down` menghentikan semua container, termasuk profil dev/tools.

Persiapan sekali saja: `cp .env.example .env`. Di mode native hostname-nya
`localhost`. Di compose, hostname ditimpa menjadi nama layanan.

Integration test storage (butuh `make dev-infra`):
`docker compose run --rm --no-deps backend-tools go test -tags integration ./internal/storage/`.

Port host (semua bind ke `127.0.0.1`, bisa diubah lewat `*_HOST_PORT` di `.env`):

| frontend nginx | vite dev | backend | ml-api | postgres | redis | seaweedfs S3 |
|---|---|---|---|---|---|---|
| 3000 | 5173 | 8080 | 8000 | 5432 | 6379 | 8333 |

Jika `S3_HOST_PORT` diubah, sesuaikan juga `S3_ENDPOINT` untuk mode native.

## 8. Keamanan & batasan saat ini

- **Belum ada autentikasi maupun rate limiting.** Siapa pun yang bisa
  menjangkau backend dapat mengirim job. **Tambahkan keduanya sebelum
  mengekspos job sungguhan** (mis. `train_model`).
- Semua port hanya bind ke `127.0.0.1`. Jangan buka ke jaringan luar sebelum
  ada auth dan TLS.
- Kredensial di `.env.example` hanya untuk dev. Ganti untuk lingkungan lain.

## 9. Belum ada (sengaja) & langkah berikutnya

| Belum ada | Catatan |
|---|---|
| Tabel domain (teks, daerah, aspek, dataset, model) | Lewat migrasi goose baru |
| Halaman dashboard sesuai mockup (Ringkasan, Peta Daerah, Training, Model & Dataset) | Tujuan tombol/link yang belum ada dikumpulkan di `frontend/src/lib/links.ts` (`TODO_HREF`) |
| Preprocessing bahasa Indonesia & training sungguhan | Jalur antrean (`train_model`) |
| Autentikasi & rate limiting | Prasyarat sebelum job sungguhan |
| CI/CD, deploy production, TLS | — |
