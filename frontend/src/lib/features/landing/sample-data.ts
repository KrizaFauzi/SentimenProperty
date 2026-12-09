// Data CONTOH untuk landing page. Tidak berasal dari backend dan selalu
// ditampilkan dengan label "Data hanyalah contoh".
import type { MapRegion, MultiPolygonCoords } from '#lib/map/leaflet.js';
import { classify, type Counts, type Sentiment } from '#lib/sentiment.js';
// Batas kabupaten/kota: BPS via geoBoundaries (CC BY 3.0 IGO), sudah disederhanakan.
import boundaries from './boundaries.json';

const shapeOf = new Map(
	boundaries.features.map((f) => [f.properties.id, f.geometry.coordinates as MultiPolygonCoords])
);

function shape(id: string): MultiPolygonCoords {
	const s = shapeOf.get(id);
	if (!s) throw new Error(`Batas wilayah '${id}' tidak ada di boundaries.json`);
	return s;
}

export type RegionSample = {
	name: string;
	mainAspect: string;
	topWords: string[];
	counts: Counts;
	interpretation: string;
	/** id fitur di boundaries.json. */
	id: string;
};

export const regions: RegionSample[] = [
	{
		name: 'Jakarta Selatan',
		mainAspect: 'Fasilitas',
		topWords: ['strategis', 'nyaman', 'aman'],
		counts: { pos: 108, neu: 55, neg: 41 },
		interpretation: 'Warga cenderung puas, terutama soal fasilitas.',
		id: 'jakarta-selatan'
	},
	{
		name: 'Surabaya',
		mainAspect: 'Banjir',
		topWords: ['genangan', 'macet', 'banjir'],
		counts: { pos: 39, neu: 56, neg: 91 },
		interpretation: 'Keluhan genangan dan banjir mendominasi saat musim hujan.',
		id: 'surabaya'
	},
	{
		name: 'Bandung',
		mainAspect: 'Akses',
		topWords: ['asri', 'macet', 'sejuk'],
		counts: { pos: 50, neu: 52, neg: 40 },
		interpretation: 'Pendapat terbelah: lingkungan asri, tetapi akses sering macet.',
		id: 'bandung'
	},
	{
		name: 'Sidoarjo',
		mainAspect: 'Harga',
		topWords: ['harga', 'sertifikat', 'akses'],
		counts: { pos: 10, neu: 8, neg: 6 },
		interpretation: 'Teks belum cukup untuk disimpulkan. Tunggu data periode berikutnya.',
		id: 'sidoarjo'
	}
];

/** Daerah contoh carousel sebagai poligon peta. */
export const regionMarkers: MapRegion[] = regions.map((r) => ({
	id: r.id,
	name: r.name,
	shape: shape(r.id),
	kind: classify(r.counts)
}));

/** Peta di kartu "Peta Daerah" (bagian Fitur): daerah contoh + beberapa kota lain di Jawa. */
export const featureMapRegions: MapRegion[] = [
	...regionMarkers,
	{ id: 'bekasi', name: 'Bekasi', shape: shape('bekasi'), kind: 'neg' },
	{ id: 'semarang', name: 'Semarang', shape: shape('semarang'), kind: 'neg' },
	{ id: 'yogyakarta', name: 'Yogyakarta', shape: shape('yogyakarta'), kind: 'pos' },
	{ id: 'malang', name: 'Malang', shape: shape('malang'), kind: 'nodata' }
];

export const daerahOptions = ['Surabaya', 'Jakarta Selatan', 'Bandung', 'Sidoarjo', 'Malang'];
export const aspekOptions = [
	'Semua aspek',
	'Harga',
	'Akses',
	'Banjir',
	'Keamanan',
	'Fasilitas',
	'Legalitas tanah'
];
export const periodeOptions = ['30 hari terakhir', '7 hari terakhir', '90 hari terakhir'];

export type CloudWord = { text: string; size: 1 | 2 | 3 | 4 | 5; sentiment: Sentiment };

/** Satu array = satu baris word cloud, sesuai susunan mockup. */
export const cloudRows: CloudWord[][] = [
	[
		{ text: 'fasilitas', size: 2, sentiment: 'neu' },
		{ text: 'akses', size: 4, sentiment: 'neu' },
		{ text: 'nyaman', size: 3, sentiment: 'pos' }
	],
	[
		{ text: 'genangan', size: 1, sentiment: 'neg' },
		{ text: 'strategis', size: 5, sentiment: 'pos' }
	],
	[
		{ text: 'macet', size: 3, sentiment: 'neg' },
		{ text: 'asri', size: 1, sentiment: 'pos' },
		{ text: 'banjir', size: 5, sentiment: 'neg' },
		{ text: 'aman', size: 3, sentiment: 'pos' }
	],
	[
		{ text: 'sertifikat', size: 1, sentiment: 'neu' },
		{ text: 'harga', size: 4, sentiment: 'neu' },
		{ text: 'rusak', size: 2, sentiment: 'neg' }
	]
];

export const preprocessSteps = ['Case folding', 'Hapus stopword', 'Lemmatisasi'];
export const trainingProgress = 72;

export const modelVersions = ['v1', 'v2', 'v3'] as const;
export const activeModel = 'v2';

export const datasets = [
	{ file: 'ulasan_properti_contoh.csv', rows: 3000 },
	{ file: 'media_sosial_okt.csv', rows: 1850 }
];

export const steps = [
	{ title: 'Unggah data', body: 'File CSV berisi teks, label, dan daerah.' },
	{ title: 'Rapikan teks', body: 'Kata dikembalikan ke bentuk dasar oleh lemmatizer bahasa Indonesia.' },
	{ title: 'Latih model', body: 'Bandingkan hasilnya dengan model yang sedang aktif.' },
	{ title: 'Baca peta', body: 'Temukan daerah dan aspek yang perlu perhatian.' }
];

/** Sebelum → sesudah preprocessing. */
export const tokenPairs = [
	{ raw: 'aksesnya', clean: 'akses' },
	{ raw: 'tidak', clean: 'tidak' },
	{ raw: 'macet', clean: 'macet' },
	{ raw: 'tapi', clean: 'tapi' },
	{ raw: 'sering', clean: 'sering' },
	{ raw: 'kebanjiran', clean: 'banjir' }
];
