// Tujuan tombol aksi. Aturan bisnis: sudah login → langsung unggah dataset,
// belum login → halaman daftar. Auth dan halamannya belum ada, jadi tujuannya
// sengaja dikosongkan dulu. Isi di satu tempat ini saja.
/** Penanda tujuan yang belum ada halamannya. Cari pemakaiannya saat halaman dibuat. */
export const TODO_HREF = '#';

export const links = {
	signup: TODO_HREF,
	uploadDataset: TODO_HREF
} as const;

/** Halaman dashboard (belum ada). Dipakai menu footer. */
export const dashboardLinks = [
	{ label: 'Ringkasan', href: TODO_HREF },
	{ label: 'Peta Daerah', href: TODO_HREF },
	{ label: 'Training', href: TODO_HREF },
	{ label: 'Model & Dataset', href: TODO_HREF }
] as const;

export const helpLinks = [
	{ label: 'Cara membaca skor', href: TODO_HREF },
	{ label: 'Format dataset CSV', href: TODO_HREF },
	{ label: 'Pertanyaan umum', href: TODO_HREF },
	{ label: 'Hubungi tim data', href: TODO_HREF }
] as const;

export const legalLinks = [
	{ label: 'Kebijakan privasi', href: TODO_HREF },
	{ label: 'Syarat penggunaan', href: TODO_HREF }
] as const;
