# Sistem Desain — Sentimen Properti

**PT Sieto Utama.** Acuan untuk landing page, footer, halaman akun, dan dashboard. Versi desktop dan HP, tema terang dan gelap.

---

## 1. Logo

Logo ada pada : 

`./frontend/src/lib/assets/logo.png`

---

## 2. Warna

### Merah brand: hanya untuk identitas dan aksi

| Token | Fungsi | Terang | Gelap |
|---|---|---|---|
| `brand` | Tombol utama, penanda aktif | `#c1121f` | `#c81e2c` |
| `brand-hover` | Tombol disorot | `#9c0d18` | `#a91825` |
| `brand-ink` | Aksen teks | `#9c0d18` (landing) · `#a80f1b` (dashboard) | `#ff9ca1` (landing) · `#ff8f94` (dashboard) |
| `brand-tint` | Peringatan, baris aktif | `#fcebec` | `#3a191d` |
| `on-brand` | Teks di atas merah | `#ffffff` | `#ffffff` |

### Netral landing page, footer, dan halaman akun

| Token | Fungsi | Terang | Gelap |
|---|---|---|---|
| `bg` | Latar halaman | `#ebe9ec` | `#1b181a` |
| `surface` | Permukaan kartu | `#ffffff` | `#242023` |
| `surface-sunken` | Latar cekung | `#e2dfe3` | `#2c282b` |
| `ink` | Teks utama | `#161314` | `#f6f2f3` |
| `ink-muted` | Teks pendukung | `#4f484a` | `#c3babd` |
| `border` | Garis kartu | `#cfc8ca` | `#443d40` |
| `border-strong` | Garis tegas | `#857b7e` | `#857b7e` |

### Netral halaman dashboard

| Token | Fungsi | Terang | Gelap |
|---|---|---|---|
| `bg` | Latar halaman | `#f7f5f5` | `#141112` |
| `surface` | Permukaan kartu | `#ffffff` | `#1e1a1b` |
| `surface-sunken` | Latar cekung | `#efecec` | `#282324` |
| `ink` | Teks utama | `#1f1a1b` | `#f4efef` |
| `ink-muted` | Teks pendukung | `#625a5c` | `#b3a9ab` |
| `border` | Garis kartu | `#ddd7d8` | `#3a3335` |
| `border-strong` | Garis tegas | `#857b7e` | `#857b7e` |

### Sentimen: selalu disertai simbol atau kata

| Label | Aturan | Terang | Gelap |
|---|---|---|---|
| ▲ Positif | Skor di atas 0,10 | `#4fae7d` | `#8bdcb0` |
| ● Netral | Skor −0,10 sampai 0,10 | `#ffffff` | `#f4efef` |
| ▼ Negatif | Skor di bawah −0,10 | `#7c2008` | `#d4603a` |
| ▨ Data kurang | Kurang dari 30 teks, diarsir | `#d3cdce` | `#494143` |

Token pendukung sentimen:

| Token | Terang | Gelap |
|---|---|---|
| `pos-ink` / `pos-tint` | `#17663f` (dashboard) · `#14583a` (landing) / `#e2f3ea` | `#8bdcb0` / `#14301f` |
| `neg-ink` / `neg-tint` | `#7c2008` / `#f8e6e0` | `#f59a79` / `#3b2018` |
| `neu-ink` / `neu-tint` | `#625a5c` / `#efecec` | `#b3a9ab` / `#282324` |
| `on-pos` / `on-neg` | `#0d2418` / `#ffffff` | `#0d2418` / `#1f1a1b` |
| `focus` | `#1f5fbf` | `#8ab4ff` |

---

## 3. Tipografi

Keluarga huruf: **Plus Jakarta Sans** untuk semua teks, **JetBrains Mono** untuk angka dan kode.

| Peran | Berat · ukuran/tinggi baris | Contoh |
|---|---|---|
| Display | 800 · 68/70 | Kenali daerahnya |
| Judul bagian | 700 · 44/48 | Suara warga. |
| Judul kartu | 700 · 26/30 | Surabaya Selatan |
| Teks besar | 600 · 18/28 | Warga cenderung puas, terutama soal fasilitas. |
| Teks isi | 400 · 14–15/22–24 | Perkiraan sentimen warga dari ulasan, media sosial, forum, dan berita. |
| Label | 600 · 12/18 | Aspek utama: Akses |
| Angka (JetBrains Mono) | 600 · 28/34 | 1.240 · 0,83 · 53% |

---

## 4. Spasi, sudut, tata letak

- **Spasi:** 4 · 8 · 12 · 16 · 24 · 32 px
- **Sudut:** 4 · 8 · 12 · 16 · 24 px · pil
  - Dashboard 8–12px · tombol landing 16px atau pil · kartu landing 24px · kartu HP 16–20px
- **Tata letak**
  - Dashboard: menu samping 208px dan konten dengan jarak 24px.
  - Landing: bento grid 12 kolom, jarak 20px, judul bagian dengan garis 2px di atasnya.
  - HP (600px ke bawah): satu kolom, jarak tepi 16px, top bar 56px dan tab bar bawah.

---

## 5. Tombol

**Tombol landing (neumorphism lembut)**

- Utama: **Daftar →** (pil merah)
- Kedua: **Lihat cara kerjanya →** (pil terang)
- Bulat: tombol panah 52px untuk slider
- Tinggi 52px, bayangan lembut timbul; saat ditekan bayangan masuk ke dalam.

**Tombol dashboard**

| Jenis | Contoh |
|---|---|
| Utama (merah) | Mulai training |
| Biasa (bergaris) | Bandingkan |
| Ghost (teks merah) | Batal |
| Nonaktif | Nonaktif |

---

## 6. Komponen

- **Label sentimen:** ▲ Positif · ● Netral · ▼ Negatif, plus batang komposisi positif/netral/negatif.
- **Isian:** kolom "Cari teks" dan bar progres training (contoh 72%).
- **Menu samping:** Ringkasan · Peta Daerah · Training · Model & Dataset. Menu aktif berlatar merah.
- **Kartu angka:** label (Teks dianalisis · 30 hari), angka mono besar (1.240), keterangan (Data contoh).
- **Tabel:** kepala bersunken, baris aktif berlatar `brand-tint`, angka rata kanan dengan huruf mono.
- **Word cloud:** ukuran kata menunjukkan frekuensi; hijau untuk kata positif, merah tua untuk negatif, abu untuk netral.

---

## 7. Navigasi HP

Dipakai di lebar 600px ke bawah. Desktop tetap memakai menu samping 208px.

**Top bar**

- Tinggi 56px, menempel di atas, latar `bg` 90% dengan blur.
- Kiri: logo (128px). Kanan: tombol ⋯ (44×44px) yang membuka menu pop-up.
- Menu pop-up: lebar minimal 208px, sudut 14px, item setinggi 44px.

**Tab bar bawah**

- 4 tab tetap: Ringkasan · Peta · Training · Model.
- Tinggi tab 54px, label 11px.
- Tab aktif: ikon dalam pil `brand-tint`, warna `brand-ink`.

**Aturan**

- Logo di kiri top bar selalu kembali ke Ringkasan.
- Menu ⋯ berisi aksi halaman itu saja, misalnya Unduh laporan atau Hapus semua filter.
- Tab bar memuat 4 halaman dashboard. Halaman lain dibuka dari isi halaman.
- Halaman akun (Sign Up, Sign In) hanya memakai top bar dengan logo, tanpa tab bar.
- Target sentuh minimal 44px.

---

## 10. Langkah training

Penanda alur **Data → Preprocessing → Latih**. Dipakai di halaman Training versi HP.

- Penanda berupa lingkaran 30px dengan label 12px di bawahnya.
- Langkah selesai diberi centang ✓, langkah aktif lingkaran merah, langkah berikutnya bernomor.
- Satu langkah satu layar. Tombol utama di bawah: Lanjut, lalu Mulai training, lalu Latih ulang.
- Hasil training disimpan sebagai versi baru dan belum aktif sampai diaktifkan di Model & Dataset.

---

## 11. Aturan

**Efek**

- Kartu bergaris tipis tanpa bayangan.
- Bayangan hanya saat kartu fitur disorot.
- Neumorphism lembut khusus tombol landing.

**Ikon dan gambar**

- Ikon garis, tebal 1,6–2px, warna mengikuti teks.
- Foto properti hanya di hero, memudar ke warna latar.

**Penulisan data**

- Format angka Indonesia: 1.240 dan 0,83.
- Skor = (positif − negatif) / total.
- Sebut periode, jumlah teks, dan bahwa data masih contoh.
- Aspek: harga, akses, banjir, keamanan, fasilitas, legalitas tanah.

**Mode gelap**

- Setiap teks memakai warna `ink` atau `ink-muted` secara tegas, jangan mewarisi hitam bawaan.
- Logo tetap merah `#c1121f` di kedua tema.
- Isian dan dropdown ikut gelap (`color-scheme: dark`).
- Setiap perubahan dibuat di versi terang dan gelap.
