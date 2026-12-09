# AGENTS.md — Sentimen Properti

Analisis sentimen properti per daerah (kabupaten/kota). Detail arsitektur, kontrak
API/antrean, port, dan cara menjalankan ada di **[`architecture.md`](architecture.md)**:
baca itu dulu, jangan salin isinya ke sini. File ini hanya ringkasan kerja dan state terkini.

## Ringkas

- Go (`backend/`) satu-satunya pintu masuk dari browser; ML di Python (`ml/`), antrean Redis.
- Jalankan: `make up` (full stack → :3000) atau `make dev-infra` + `make dev-fe` / `make dev-be` /
  `make dev-ml-api` / `make dev-ml-worker` (dev → :5173). Cek: `make lint`, `make test`.
- Python tidak dijalankan di host; selalu lewat container (lihat `architecture.md` §7).
- Frontend: `cd frontend && bun run check && bun run test && bun run build`.

## State frontend (2026-12-09)

| Rute | Isi |
|---|---|
| `/` | Landing page, **data contoh** (tidak memanggil backend). Kode: `src/lib/features/landing/` |
| `/health_info` | Cek integrasi: status layanan, job `ping`, demo peta/grafik (`src/lib/components/`) |

Struktur `frontend/src/lib/`:

- `ui/` komponen dasar (Icon, Logo, PillButton, SentimentChip, ThemeToggle).
- `features/<fitur>/` komponen per fitur; dashboard nanti di `features/dashboard/`.
- `map/leaflet.ts` pemuat Leaflet + Geoman bersama dan tipe `MapRegion`.
- `api.ts`, `sentiment.ts`, `theme.ts`, `links.ts`: logika murni, ada unit test.
- `assets/` gambar yang di-import (favicon, logo, foto hero).

## Konvensi frontend

- Import pakai alias `#lib/...` dengan ekstensi `.js` untuk modul TS.
- Warna hanya lewat token `--sp-*` / kelas Tailwind di `src/routes/layout.css`, bukan hex.
  Tema gelap = `<html data-theme="dark">`.
- **Gambar:** taruh di `src/lib/assets/` dan import, atau pakai `<enhanced:img>`
  (`@sveltejs/enhanced-img`: AVIF/WebP, srcset, width/height, nama ber-hash → cache 1 tahun
  di nginx). `static/` hanya untuk file yang butuh URL tetap (`robots.txt`, nanti og-image/manifest).
- **Peta:** muat Leaflet lewat `loadLeaflet()` (Geoman butuh `L` global, jadi urutannya penting).
  Daerah diwarnai lewat kelas CSS `sp-pos|neu|neg|nodata`, bukan opsi warna Leaflet, agar ikut tema.
  Zoom selalu bulat (zoom pecahan memunculkan garis antar-tile).
- Aturan sentimen (skor, ambang ±0,1, minimal 30 teks) hanya di `sentiment.ts`.

## Perubahan 2026-12-09 (belum di-commit)

1. **Gambar keluar dari `static/`.** `logo.png` dan `hero-house.webp` pindah ke `src/lib/assets/`;
   hero memakai `<enhanced:img>`, logo di-import lalu dipasang sebagai CSS mask.
   Plugin `enhancedImages()` didaftarkan di `vite.config.ts` sebelum `sveltekit()`.
2. **Peta landing: SVG ilustratif → Leaflet + Geoman** (`features/landing/RegionMap.svelte`),
   dipakai di carousel `RegionPreview` (fokus + `flyToBounds` ke daerah terpilih) dan kartu
   "Peta Daerah" di `FeatureTools` (8 daerah se-Jawa). Scroll-zoom dan keyboard peta dimatikan
   supaya halaman tetap bisa di-scroll dan panah tetap milik carousel.
3. **Batas wilayah asli** di `features/landing/boundaries.json` (8 kab/kota, 27 KB): BPS 2020 via
   geoBoundaries, lisensi CC BY 3.0 IGO, atribusi wajib tampil di peta. Diekstrak dari
   `gbOpen/IDN/ADM2` versi simplified. Jangan pakai GADM (lisensi non-komersial).
   `sample-data.ts` merujuk batas lewat `id` daerah.

## Catatan & pekerjaan terbuka

- **Hasil gambar Geoman tidak disimpan**; hilang saat refresh.
- **Tile dari `tile.openstreetmap.org`** hanya untuk dev. Kebijakannya melarang trafik produksi
  berat: ganti penyedia (MapTiler/Stadia/self-host) sebelum rilis.
- Di tema gelap, tile dibalik warnanya lewat CSS filter; kontrol Leaflet/Geoman dan atribusi
  masih putih.
- Di kartu "Peta Daerah", wilayah tampil kecil karena seluruh Jawa dimuat. Ini diterima apa adanya.
- `docs/superpowers/plans/2026-12-09-landing-page.md` masih menyebut peta SVG dan `static/img/`.
- Logo masih PNG; ganti ke SVG (`src/lib/assets/logo.svg`) jika tersedia.
- Belum ada: auth, rate limiting, tabel domain, dashboard, CI/CD (lihat `architecture.md` §8–9).
