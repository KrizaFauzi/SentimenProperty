# Landing Page (`/`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ganti placeholder `/` dengan landing page sesuai mockup `Landing Page.png` (terang) dan `Landing Page (Gelap).png` (gelap), memakai token dari `Sistem Desain.png`.

**Architecture:** Halaman statis di SvelteKit SPA. Semua data di landing adalah **contoh** (tidak memanggil backend), disimpan di satu modul data. Token desain jadi CSS variable + `@theme` Tailwind v4 di `layout.css`. Tema gelap lewat atribut `data-theme="dark"` di `<html>`, sehingga dashboard nanti tinggal memakai token yang sama. Peta di landing berupa SVG poligon ilustratif, bukan Leaflet (Leaflet untuk peta sungguhan di dashboard).

**Tech Stack:** SvelteKit 2 (runes), Tailwind v4, TypeScript, vitest (env node), bun. Tambahan: `@fontsource-variable/plus-jakarta-sans`, `@fontsource/jetbrains-mono` (font di-host sendiri, tanpa Google Fonts).

**Spec:** Mockup di `../UI_sentimen_property/`: `Landing Page.png`, `Landing Page (Gelap).png`, `Footer Website*.png`, `Sistem Desain.png`.

## Global Constraints

- Mockup adalah arah visual yang dikunci: ikuti layout, warna, dan copy apa adanya.
- Warna (terang / gelap), nama token persis:
  - `brand` #c1121f / #c81e2c · `brand-hover` #9c0d18 / #a91825 · `brand-ink` #9c0d18 / #ff9ca1 · `brand-tint` #fcebec / #3a191d
  - Landing: `bg` #ebe9ec / #1b181a · `surface` #ffffff / #242023 · `ink` #161314 / #f6f2f3 · `ink-muted` #4f484a / #c3babd
  - Sentimen: `pos` #4fae7d / #8bdcb0 · `neu` #ffffff / #f4efef · `neg` #7c2008 / #d4603a · `nodata` #d3cdce / #494143
- Merah brand hanya untuk identitas dan aksi. Sentimen **selalu** disertai simbol/kata (▲ Positif, ● Netral, ▼ Negatif, ▨ Data kurang).
- Tipografi: Plus Jakarta Sans untuk semua teks, JetBrains Mono untuk angka dan kode. Skala: Display 800 68/70 · Judul bagian 700 44/48 · Judul kartu 700 26/30 · Teks besar 600 18/28 · Teks isi 400 14–15/22–24 · Label 600 12/18 · Angka mono 600 28/34.
- Layout landing: grid bento 12 kolom, jarak 20px, judul bagian dengan garis 2px di atasnya. Kartu landing radius 24px, tombol landing pil dengan neumorphism lembut.
- Efek: kartu bergaris tipis tanpa bayangan. Bayangan hanya untuk kartu fitur yang disorot. Ikon garis, tebal 1,6–2px, warna mengikuti teks.
- Format angka Indonesia: `1.240`, `0,83`. Skor = (positif − negatif) / total. Positif > 0,10, Netral −0,10 sampai 0,10, Negatif < −0,10. Data kurang: < 30 teks.
- Copy berbahasa Indonesia, sama persis dengan mockup. Label "Data hanyalah contoh" wajib tampil di preview.
- Import memakai alias `#lib/...` dengan ekstensi `.js` untuk modul TS.
- Responsif sampai 360px, fokus keyboard terlihat, `prefers-reduced-motion` dihormati.

## Review Focus

1. **Tema tersimpan & flash:** pengguna memilih gelap lalu memuat ulang. Halaman harus langsung gelap tanpa kedipan terang. Diuji di Task 1 (`resolveTheme`) dan skrip inline di `app.html`.
2. **localStorage tidak tersedia** (mode privat / diblokir): toggle tetap berfungsi untuk sesi itu, tanpa error. Diuji di Task 1.
3. **Carousel di ujung:** tekan ← di slide pertama → ke slide terakhir (melingkar). Diuji di Task 2 (`wrapIndex`).
4. **"Coba sentimen" dengan daerah yang tidak ada di data contoh:** tetap memberi umpan balik (pesan "Belum ada contoh untuk daerah ini"), bukan diam. Diuji di Task 2 (`findRegionIndex` → `-1`).
5. **Layar sempit (360px):** judul hero 68px tidak boleh meluber, bento jadi satu kolom, nav menjadi ringkas. Diverifikasi lewat screenshot di Task 6.

---

## File Structure

> Diperbarui setelah implementasi (2026-12-09): struktur berbasis fitur.

```
frontend/
  src/app.html                         # lang="id", skrip tema anti-flash
  src/routes/layout.css                # token, @theme, font
  src/routes/+page.svelte              # hanya <svelte:head> + <LandingPage />
  src/lib/theme.ts (+test)             # logika tema
  src/lib/sentiment.ts (+test)         # aturan sentimen bersama (skor, label, format)
  src/lib/links.ts                     # semua tujuan link; TODO_HREF untuk yang belum ada
  src/lib/ui/                          # primitif desain: Icon, Logo, PillButton, SentimentChip, ThemeToggle
  src/lib/features/landing/            # LandingPage + section + sample-data.ts (+test)
  static/image/                        # logo.png, hero-house(-960).webp
```

---

### Task 1: Token desain, font, dan tema

**Files:**
- Modify: `frontend/package.json`, `frontend/src/app.html`, `frontend/src/routes/layout.css`
- Create: `frontend/src/lib/theme.ts`, `frontend/src/lib/theme.test.ts`, `frontend/src/lib/components/ui/ThemeToggle.svelte`

**Interfaces:**
- Produces: `type Theme = 'light' | 'dark'`; `resolveTheme(stored: string | null, prefersDark: boolean): Theme`; `readStoredTheme(): string | null` (null jika localStorage error); `applyTheme(t: Theme): void` (set `document.documentElement.dataset.theme` + simpan, abaikan error simpan). Kunci storage: `'sp-theme'`.
- Produces (CSS): kelas Tailwind `bg-bg`, `bg-surface`, `text-ink`, `text-ink-muted`, `bg-brand`, `hover:bg-brand-hover`, `text-brand-ink`, `bg-brand-tint`, `bg-pos/neu/neg/nodata`, `border-line`, `font-sans`, `font-mono`; utilitas `neumorph` untuk tombol pil.

- [ ] **Step 1: Tulis test gagal** di `theme.test.ts`:
  - `resolveTheme('dark', false) === 'dark'`, `resolveTheme('light', true) === 'light'`
  - `resolveTheme(null, true) === 'dark'`, `resolveTheme('ngawur', false) === 'light'`
  - `readStoredTheme()` mengembalikan `null` saat `localStorage.getItem` melempar (stub global).
  - `applyTheme('dark')` tidak melempar saat `localStorage.setItem` melempar (stub `document` + `localStorage`).
- [ ] **Step 2:** `cd frontend && bun run test` → FAIL (modul tidak ada).
- [ ] **Step 3: Implementasi `theme.ts`.**
- [ ] **Step 4:** `bun run test` → PASS.
- [ ] **Step 5: Token & font.** `bun add @fontsource-variable/plus-jakarta-sans @fontsource/jetbrains-mono`. Di `layout.css`: import font, `:root` + `[data-theme='dark']` berisi variable warna dari Global Constraints, `@theme inline` memetakan ke `--color-*` dan `--font-sans/mono`, `@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *))`, `body { @apply bg-bg text-ink font-sans; }`, `@media (prefers-reduced-motion: reduce)` mematikan transisi.
- [ ] **Step 6: `app.html`.** `lang="id"`; skrip inline sebelum `%sveltekit.head%` yang menjalankan logika `resolveTheme` yang sama (versi inline, try/catch) agar tidak ada flash.
- [ ] **Step 7: `ThemeToggle.svelte`.** Tombol bulat 40px, ikon bulan (terang) / matahari (gelap), `aria-label="Ganti ke tema gelap|terang"`, `aria-pressed`.
- [ ] **Step 8:** `bun run check` → 0 error. Commit `feat(frontend): design tokens, fonts, and theme toggle`.

### Task 2: Data contoh dan logika sentimen

**Files:**
- Create: `frontend/src/lib/landing/sentiment.ts`, `sentiment.test.ts`, `frontend/src/lib/landing/data.ts`

**Interfaces:**
- Produces (`sentiment.ts`):
  - `type Sentiment = 'pos' | 'neu' | 'neg' | 'nodata'`
  - `score(c: { pos: number; neu: number; neg: number }): number` → (pos − neg) / total, 0 jika total 0
  - `classify(c): Sentiment` → `nodata` jika total < 30, lalu ambang ±0,10
  - `pct(part: number, total: number): string` → `"53%"` (dibulatkan)
  - `formatNumber(n: number): string` → `Intl.NumberFormat('id-ID')`
  - `wrapIndex(i: number, length: number): number`
  - `findRegionIndex(regions: { name: string }[], name: string): number` (case-insensitive, −1 jika tidak ada)
- Produces (`data.ts`): `regions: RegionSample[]` dengan `RegionSample = { id; name; mainAspect; topWords: string[]; counts: {pos;neu;neg}; interpretation; highlight: string /* id poligon */ }` — 4 entri: Jakarta Selatan (204 teks, 53/27/20, Fasilitas, "strategis, nyaman, aman", "Warga cenderung puas, terutama soal fasilitas."), plus Surabaya, Bandung, Sidoarjo dengan angka yang masuk akal dan salah satunya negatif; `mapPolygons: { id: string; d: string }[]` (±9 poligon, viewBox 0 0 380 240, bentuk mengikuti mockup); `featureMapFills: Record<string, Sentiment>`; `words: { text; weight: 1–5; sentiment }[]` (fasilitas, akses, nyaman, genangan, strategis, macet, asri, banjir, aman, sertifikat, harga, rusak); `preprocessSteps`, `modelVersions = ['v1','v2','v3']`, `activeModel = 'v2'`, `datasets` (`ulasan_properti_contoh.csv` 3000, `media_sosial_okt.csv` 1850), `steps` (4 langkah Cara kerja), `tokenPairs` (aksesnya→akses, tidak→tidak, macet→macet, tapi→tapi, sering→sering, kebanjiran→banjir; tandai yang berubah), `daerahOptions`, `aspekOptions` (Semua aspek, Harga, Akses, Banjir, Keamanan, Fasilitas, Legalitas tanah), `periodeOptions` (7/30/90 hari terakhir).

- [ ] **Step 1: Test gagal:** `score({pos:108,neu:55,neg:41})` ≈ 0,328; `classify` → `'pos'`; `classify({pos:5,neu:5,neg:5})` → `'nodata'`; `classify({pos:40,neu:20,neg:40})` → `'neu'`; batas: skor tepat 0,10 → `'neu'`; `formatNumber(3000) === '3.000'`; `pct(108,204) === '53%'`; `wrapIndex(-1,4) === 3`, `wrapIndex(4,4) === 0`; `findRegionIndex(regions,'surabaya') >= 0`, `findRegionIndex(regions,'Malang') === -1`; setiap `regions[i].highlight` ada di `mapPolygons`.
- [ ] **Step 2:** `bun run test` → FAIL.
- [ ] **Step 3:** Implementasi kedua modul.
- [ ] **Step 4:** `bun run test` → PASS. Commit `feat(frontend): landing sample data and sentiment helpers`.

### Task 3: Komponen UI dasar dan header

**Files:**
- Create: `ui/Logo.svelte`, `ui/PillButton.svelte`, `ui/SentimentChip.svelte`, `landing/SiteHeader.svelte`

**Interfaces:**
- Consumes: token Task 1, `Sentiment` dari Task 2, `ThemeToggle`.
- Produces: `<Logo class?: string />` (SVG `role="img" aria-label="Sentimen Properti"`, warna `currentColor` = brand); `<PillButton variant: 'primary'|'ghost'|'icon' href?: string type?: string icon?: 'arrow'|'arrow-left'|'upload' >`; `<SentimentChip kind: Sentiment />` (teks + simbol tetap, warna dari token); `<SiteHeader />`.

- [ ] **Step 1: Logo** — wordmark "sentimen properti" Plus Jakarta Sans 700/500, gelembung kecil di atas "i" pada "sentimen" dan atap rumah di atas "i" pada "properti". **Jika pengguna mengirim SVG resmi, pakai itu** (lihat Pertanyaan Terbuka).
- [ ] **Step 2: PillButton** — pil `rounded-full`, primary = brand + bayangan neumorph lembut, ghost = surface + neumorph, `focus-visible:outline-2 outline-brand`.
- [ ] **Step 3: SiteHeader** — logo kiri; kanan: kapsul putih (surface, 80% opacity, backdrop-blur) berisi link `Preview` `#preview`, `Fitur` `#fitur`, `Cara kerja` `#cara-kerja`, `Kontak` `#kontak`, ThemeToggle, PillButton "Daftar". Di < md: link disembunyikan, hanya toggle + Daftar.
- [ ] **Step 4:** Pasang sementara di `+page.svelte`, `bun run dev`, screenshot terang & gelap dibandingkan dengan mockup bagian atas. `bun run check` → 0 error. Commit `feat(frontend): logo, pill buttons, sentiment chip, header`.

### Task 4: Hero, pencarian cepat, dan preview "Suara warga"

**Files:**
- Create: `landing/Hero.svelte`, `landing/QuickSearch.svelte`, `landing/RegionMap.svelte`, `landing/RegionPreview.svelte`, `static/img/hero-house.jpg`

**Interfaces:**
- Consumes: `regions`, `mapPolygons`, opsi select, `classify`, `pct`, `formatNumber`, `wrapIndex`, `findRegionIndex`.
- Produces: `<RegionMap polygons fills: Record<string, Sentiment | 'empty'> />` (poligon `empty` = surface, `nodata` = pola arsir SVG `<pattern>`; stroke ink-muted 1.5px); `<QuickSearch onsearch: (q: {daerah; aspek; periode}) => void />`; `<RegionPreview bind:index />`.

- [ ] **Step 1: Hero** — dua kolom; foto di kanan memenuhi tepi atas-kanan halaman (di belakang header), memudar ke `bg` lewat `mask-image: linear-gradient(to left, black 55%, transparent)` dan gradien bawah. Eyebrow "Lebih dari sekadar lokasi" (label 12px, tracking lebar, uppercase sesuai mockup). H1 display 800 68/70: "Kenali daerahnya **sebelum** memilih properti." dengan "sebelum" `text-brand-ink`. Paragraf, PillButton "Daftar" + ghost "Lihat cara kerjanya" → `#cara-kerja`. Mobile: foto di atas judul, judul `clamp(2.75rem, 9vw, 4.25rem)`. `alt` foto: "Rumah dua lantai bercat merah dengan halaman rumput".
- [ ] **Step 2: QuickSearch** — kartu surface radius 24px, tiga `<label>` + `<select>` (Daerah/Aspek/Periode), PillButton primary "Coba sentimen" `type="submit"`. Di < md menumpuk.
- [ ] **Step 3: RegionPreview** (`id="preview"`) — judul "Suara warga." + baris kedua "Terbaca per daerah." (brand-ink), catatan kanan "Data hanyalah contoh". Kartu dua kolom: kiri RegionMap di panel abu (bg) dengan poligon `highlight` diwarnai sesuai `classify`; kanan SentimentChip, nama daerah (judul kartu), "Aspek utama: …", "Kata yang sering muncul: a · b · c", grid angka mono (Teks, Positif, Netral, Negatif), blok "Interpretasi" dengan garis kiri brand. Kontrol: tombol ikon ←/→ + 4 titik (`role="tablist"`, titik aktif brand). Region `aria-live="polite"`. Tombol ←/→ di keyboard juga berfungsi saat fokus di carousel.
- [ ] **Step 4: Sambungkan** di `+page.svelte`: `onsearch` → `findRegionIndex`; ketemu → set `index` dan scroll ke `#preview`; −1 → tampilkan pesan "Belum ada contoh untuk {daerah}. Coba Jakarta Selatan, Surabaya, Bandung, atau Sidoarjo." di bawah form.
- [ ] **Step 5:** Screenshot terang/gelap 1440px vs mockup, cek keyboard (Tab ke semua kontrol). `bun run check`. Commit `feat(frontend): hero, quick search, region preview carousel`.

### Task 5: "4 Tools", "Cara kerja", footer

**Files:**
- Create: `landing/FeatureTools.svelte`, `landing/HowItWorks.svelte`, `landing/SiteFooter.svelte`

**Interfaces:**
- Consumes: `RegionMap`, `featureMapFills`, `words`, `preprocessSteps`, `modelVersions`, `datasets`, `steps`, `tokenPairs`, `SentimentChip`, `formatNumber`.

- [ ] **Step 1: Kepala bagian** (dipakai di Fitur & Cara kerja): garis 2px ink di atas, label kecil kiri ("Fitur" / "Cara kerja"), judul bagian kanan ("4 Tools" / "Dari teks mentah ke keputusan").
- [ ] **Step 2: FeatureTools** (`id="fitur"`) — bento 12 kolom: Peta Daerah (7 kol, 2 baris, RegionMap dengan `featureMapFills`, legenda 4 chip), Word Cloud (5 kol: kata `flex-wrap` rata tengah, ukuran dari `weight`, warna pos/ink/neg, legenda), Training (5 kol: chip preprocessing, "kebanjiran → banjir", progress bar brand 72%), Model & Dataset (12 kol: deskripsi, segmen v1 / **v2 · Aktif** / v3, daftar dataset mono). Ikon garis inline SVG stroke 1.75. Satu kartu disorot (Peta Daerah) memakai bayangan halus; lainnya hanya border.
- [ ] **Step 3: HowItWorks** (`id="cara-kerja"`) — 4 kartu bernomor (angka besar brand-ink), lalu "Hasilnya bisa diperiksa" (7 kol, pasangan token mono sebelum/sesudah; yang berubah bergaris brand + bg brand-tint) dan "Mulai dari data yang Anda punya" (5 kol, PillButton "Unggah dataset" ikon upload).
- [ ] **Step 4: SiteFooter** (`id="kontak"`) — sesuai `Footer Website.png`: kartu logo + deskripsi + 3 chip; kartu Menu (Ringkasan, Peta Daerah, Training, Model & Dataset); kartu Bantuan (Cara membaca skor, Format dataset CSV, Pertanyaan umum, Hubungi tim data); kartu Kontak (PT Sieto Utama, alamat, `mailto:erakita.ind@gmail.com`); kartu disclaimer; baris bawah "© 2026 PT Sieto Utama. Hak cipta dilindungi." + Kebijakan privasi, Syarat penggunaan.
- [ ] **Step 5:** Screenshot vs mockup (terang & gelap). `bun run check`. Commit `feat(frontend): tools bento, how-it-works, footer`.

### Task 6: Responsif, aksesibilitas, dokumentasi

**Files:**
- Modify: `frontend/src/routes/+page.svelte`, `architecture.md` (tabel halaman: `/` = landing page)

- [ ] **Step 1:** Screenshot di 360, 768, 1440px, terang & gelap. Perbaiki overflow (judul hero, tabel angka, bento → 1 kolom di < md, 2 kolom di md).
- [ ] **Step 2:** Cek: `<title>` "Sentimen Properti — Kenali daerahnya sebelum memilih properti", meta description, satu `<h1>`, urutan heading benar, kontras teks muted ≥ 4.5:1 di kedua tema, fokus terlihat, tidak ada animasi saat `prefers-reduced-motion`.
- [ ] **Step 3:** `make lint` dan `make test` hijau (bagian frontend). `/health_info` masih berfungsi.
- [ ] **Step 4:** Update `architecture.md`. Commit `docs: landing page replaces placeholder`.

## Pertanyaan Terbuka (perlu jawaban pengguna sebelum Task 3–4)

1. **Foto rumah hero** — kirim file aslinya (JPG/WebP, lebar ≥ 1600px, hak pakai jelas). Tanpa itu, sementara dipakai placeholder gradien.
2. **Logo** — ada SVG resmi? Jika tidak, Logo.svelte dibuat ulang dari mockup.
3. **Tujuan tombol** "Daftar", "Unggah dataset", dan menu footer — halamannya belum ada. Usulan: sementara ke anchor di halaman (`#kontak`, `#fitur`) sampai dashboard/auth dibuat.
