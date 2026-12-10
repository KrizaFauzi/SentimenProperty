<div align="center">

<img src="frontend/src/lib/assets/logo.png" alt="Logo Sentimen Properti" width="360" />

<p>
  Analisis sentimen publik terhadap properti, dipetakan per daerah,<br />
  untuk membantu perusahaan properti memutuskan langkah di tiap daerah.
</p>

<p>
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go 1.27" />
  <img src="https://img.shields.io/badge/Python-3.13-3776AB?logo=python&logoColor=white" alt="Python 3.13" />
  <img src="https://img.shields.io/badge/SvelteKit-SPA-FF3E00?logo=svelte&logoColor=white" alt="SvelteKit" />
  <img src="https://img.shields.io/badge/PostgreSQL-17%20%2B%20PostGIS-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL 17 + PostGIS" />
  <img src="https://img.shields.io/badge/Redis-8-FF4438?logo=redis&logoColor=white" alt="Redis 8" />
  <img src="https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white" alt="Docker Compose" />
</p>

</div>

---

Teks dari ulasan, media sosial, forum, dan berita diolah menjadi skor sentimen per daerah dan
per aspek: harga, akses, banjir, keamanan, fasilitas, dan legalitas tanah.

## Teknologi

| Bagian | Teknologi |
|---|---|
| Frontend | SvelteKit (SPA), Tailwind v4, Leaflet + Geoman, Chart.js, Motion; disajikan nginx |
| Backend | Go (`net/http`), pgx, goose, go-redis, aws-sdk-go-v2 |
| ML | Python, FastAPI (`ml-api`) dan worker antrean (`ml-worker`), scikit-learn, pandas |
| Data | PostgreSQL 17 + PostGIS, Redis 8 (antrean job), SeaweedFS (penyimpanan S3) |

Browser hanya berbicara dengan backend Go. Pekerjaan ML yang cepat lewat HTTP ke `ml-api`,
sedangkan yang lama (training) lewat antrean Redis ke `ml-worker`. Penjelasan lengkapnya ada di
[`architecture.md`](architecture.md).

## Prasyarat

- Docker dengan Docker Compose
- `make`
- Untuk mode dev: Go 1.27+ (backend) dan [bun](https://bun.sh) (frontend)

Python **tidak** perlu dipasang di host: semua perintah ML berjalan di container.

## Mulai

```sh
cp .env.example .env
```

Lalu pilih salah satu mode:

| Mode | Perintah | Buka |
|---|---|---|
| Dev harian (hot reload, satu terminal) | `make dev` | http://localhost:5173 |
| Full stack (seperti production) | `make up` | http://localhost:3000 |

Di mode full stack, perubahan kode butuh `make restart` (atau `make restart S="backend"`).
Hentikan semua container dengan `make down`. Jalankan `make` tanpa argumen untuk melihat
semua perintah.

## Halaman

| Rute | Isi |
|---|---|
| `/` | Landing page dengan data contoh (tidak memanggil backend) |
| `/health_info` | Cek integrasi: status layanan, job `ping`, demo peta dan grafik |

## Pemeriksaan

```sh
make lint   # gofmt + go vet, ruff, svelte-check
make test   # go test, pytest, vitest
```

Khusus frontend:

```sh
cd frontend && bun run check && bun run test && bun run build
```

## Struktur repo

```
backend/              Go: satu-satunya API publik
ml/                   Python: ml-api dan ml-worker (satu image)
frontend/             SvelteKit SPA
docker/<image>/       compose.yaml dan Dockerfile per image
docker-compose.yaml   hanya meng-include docker/*/compose.yaml
scripts/dev.sh        dipakai make dev
```

## Dokumen

| Dokumen | Isi |
|---|---|
| [`architecture.md`](architecture.md) | Arsitektur, kontrak API dan antrean, port, cara menjalankan |
| [`SYSTEM DESIGN.md`](<SYSTEM DESIGN.md>) | Sistem desain: warna, tipografi, komponen, navigasi HP |
| [`AGENTS.md`](AGENTS.md) | Konvensi kode dan state kerja terkini |

## Catatan

- Semua port hanya bind ke `127.0.0.1`. Belum ada autentikasi maupun rate limiting, jadi
  jangan buka ke jaringan luar.
- Kredensial di `.env.example` hanya untuk dev.
- Tile peta dari `tile.openstreetmap.org` hanya untuk dev; ganti penyedia sebelum rilis.
- Batas wilayah: BPS 2020 via [geoBoundaries](https://www.geoboundaries.org), lisensi
  CC BY 3.0 IGO.
