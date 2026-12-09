<script lang="ts">
	import 'leaflet/dist/leaflet.css';
	import '@geoman-io/leaflet-geoman-free/dist/leaflet-geoman.css';
	import type { Map as LeafletMap, Polygon } from 'leaflet';
	import { onMount } from 'svelte';
	import { loadLeaflet, OSM_ATTRIBUTION, OSM_TILES, type MapRegion } from '#lib/map/leaflet.js';

	// Peta Leaflet + toolbar Geoman. Tiap daerah = poligon batas wilayahnya,
	// diwarnai lewat kelas CSS (sp-pos/neu/neg/nodata) agar ikut token tema.
	let {
		regions,
		focus,
		label,
		class: cls = ''
	}: {
		/** Harus referensi stabil: array baru = semua poligon digambar ulang. */
		regions: MapRegion[];
		/** id daerah yang disorot dan diperbesar; tanpa ini peta memuat semua daerah. */
		focus?: string;
		label: string;
		class?: string;
	} = $props();

	let el: HTMLDivElement;
	let L = $state.raw<typeof import('leaflet')>();
	let map = $state.raw<LeafletMap>();
	let shapes = $state.raw(new Map<string, Polygon>());

	onMount(() => {
		let disposed = false;
		let m: LeafletMap | undefined;
		let ro: ResizeObserver | undefined;

		loadLeaflet().then((lib) => {
			if (disposed) return;
			// Scroll & keyboard dimatikan: halaman tetap bisa di-scroll melewati peta,
			// dan tombol panah tetap milik carousel.
			// Zoom tetap bulat: zoom pecahan memunculkan garis tipis di antara tile.
			m = lib.map(el, { scrollWheelZoom: false, keyboard: false });
			m.attributionControl.setPrefix(false);
			lib.tileLayer(OSM_TILES, { maxZoom: 19, attribution: OSM_ATTRIBUTION }).addTo(m);
			m.pm.addControls({
				position: 'topleft',
				drawMarker: false,
				drawCircleMarker: false,
				drawPolyline: false,
				drawText: false,
				cutPolygon: false,
				rotateMode: false
			});
			ro = new ResizeObserver(() => m?.invalidateSize());
			ro.observe(el);
			L = lib;
			map = m;
		});

		return () => {
			disposed = true;
			ro?.disconnect();
			m?.remove();
		};
	});

	$effect(() => {
		if (!L || !map) return;
		const group = L.layerGroup().addTo(map);
		const next = new Map<string, Polygon>();
		for (const r of regions) {
			// GeoJSON menyimpan [lng, lat]; Leaflet butuh [lat, lng].
			const latlngs = L.GeoJSON.coordsToLatLngs(r.shape, 2);
			const p = L.polygon(latlngs, { className: `sp-region sp-${r.kind}` }).bindTooltip(r.name, {
				sticky: true
			});
			p.addTo(group);
			next.set(r.id, p);
		}
		shapes = next;
		return () => group.remove();
	});

	let placed = false;

	$effect(() => {
		if (!L || !map || shapes.size === 0) return;

		// Batas poligon dihitung dari titiknya sendiri, jadi aman dipakai
		// sebelum peta punya tampilan awal.
		const target = focus ? shapes.get(focus) : undefined;
		const bounds = L.latLngBounds([]);
		for (const p of target ? [target] : shapes.values()) bounds.extend(p.getBounds());

		const opts = { padding: [24, 24] as [number, number], maxZoom: 12 };
		const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
		// flyTo butuh tampilan awal dan ukuran > 0 (kalau tidak, hasilnya NaN).
		const size = map.getSize();
		if (!placed || reduce || size.x === 0 || size.y === 0) map.fitBounds(bounds, opts);
		else map.flyToBounds(bounds, { ...opts, duration: 0.8 });
		placed = true;

		for (const [id, p] of shapes) {
			p.getElement()?.classList.toggle('sp-focus', id === focus);
			if (id === focus) p.bringToFront();
		}
	});
</script>

<div class="isolate w-full {cls}">
	<div
		bind:this={el}
		role="region"
		aria-label={label}
		class="aspect-[380/250] w-full overflow-hidden rounded-xl"
	></div>
</div>

<style>
	div :global(.leaflet-container) {
		background: var(--sp-bg);
		font: inherit;
	}
	/* Tile OSM hanya punya versi terang: dibalik agar menyatu dengan tema gelap. */
	:global([data-theme='dark']) div :global(.leaflet-tile-pane) {
		filter: invert(1) hue-rotate(180deg) brightness(0.95) contrast(0.9);
	}

	div :global(.sp-region) {
		stroke: var(--sp-ink-muted);
		stroke-width: 1.5;
		fill-opacity: 0.6;
		transition:
			fill 0.3s,
			stroke-width 0.3s;
	}
	div :global(.sp-pos) {
		fill: var(--sp-pos);
	}
	div :global(.sp-neu) {
		fill: var(--sp-neu);
	}
	div :global(.sp-neg) {
		fill: var(--sp-neg);
	}
	div :global(.sp-nodata) {
		fill: var(--sp-nodata);
		stroke-dasharray: 4 3;
	}
	div :global(.sp-region.sp-focus) {
		stroke: var(--sp-ink);
		stroke-width: 3;
		fill-opacity: 0.75;
	}
</style>
