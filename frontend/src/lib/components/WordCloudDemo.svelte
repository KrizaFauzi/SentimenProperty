<script lang="ts">
	import { onMount } from 'svelte';
	import { Chart, LinearScale } from 'chart.js';
	import { WordCloudController, WordElement } from 'chartjs-chart-wordcloud';

	Chart.register(WordCloudController, WordElement, LinearScale);

	const words: [string, number][] = [
		['banjir', 60], ['akses', 52], ['strategis', 44], ['macet', 40], ['harga', 36],
		['nyaman', 28], ['aman', 26], ['sengketa', 22], ['dekat', 20], ['tanah', 18]
	];

	let canvas: HTMLCanvasElement;

	onMount(() => {
		const chart = new Chart(canvas, {
			type: 'wordCloud',
			data: {
				labels: words.map(([w]) => w),
				datasets: [{ data: words.map(([, n]) => n), color: '#3f3f46' }]
			},
			options: {
				maintainAspectRatio: false, plugins: { legend: { display: false }, tooltip: { enabled: false } } }
		});
		return () => chart.destroy();
	});
</script>

<section class="rounded-lg border border-zinc-200 bg-white p-4">
	<h2 class="mb-3 font-semibold">Word cloud (data dummy)</h2>
	<!-- Kontainer bertinggi tetap: canvas responsif Chart.js butuh induk dengan ukuran pasti. -->
	<div class="relative h-64"><canvas bind:this={canvas}></canvas></div>
</section>
