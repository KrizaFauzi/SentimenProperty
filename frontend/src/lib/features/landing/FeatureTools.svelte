<script lang="ts">
	import { formatNumber, type Sentiment } from '#lib/sentiment.js';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import SentimentChip from '#lib/ui/SentimentChip.svelte';
	import RegionMap from './RegionMap.svelte';
	import SectionHeader from './SectionHeader.svelte';
	import {
		activeModel,
		cloudRows,
		datasets,
		featureMapRegions,
		modelVersions,
		preprocessSteps,
		trainingProgress
	} from './sample-data';

	const wordSize = { 1: 'text-[12px]', 2: 'text-[15px]', 3: 'text-[20px]', 4: 'text-[24px]', 5: 'text-[34px]' };
	const wordColor: Record<Sentiment, string> = {
		pos: 'text-pos',
		neu: 'text-ink',
		neg: 'text-brand-ink',
		nodata: 'text-ink-muted'
	};
	const card = 'rounded-card border border-line bg-surface p-6';
</script>

{#snippet title(icon: IconName, text: string, desc?: string, big = false)}
	<div class="flex gap-3">
		<Icon name={icon} size={big ? 20 : 18} class="mt-1 shrink-0 text-brand-ink" />
		<div>
			<h3 class="{big ? 'text-[26px] leading-[30px]' : 'text-lg leading-7'} font-bold tracking-[-0.02em]">
				{text}
			</h3>
			{#if desc}<p class="mt-1 text-[13px] leading-5 text-ink-muted">{desc}</p>{/if}
		</div>
	</div>
{/snippet}

<section aria-labelledby="fitur-title" id="fitur" class="container-page scroll-mt-6 pt-20">
	<SectionHeader id="fitur-title" label="Fitur" title="4 Tools" />

	<div class="mt-6 grid gap-5 md:grid-cols-12">
		<article class="{card} flex flex-col shadow-soft md:col-span-7 md:row-span-2">
			{@render title('map', 'Peta Daerah', 'Warna tiap daerah menunjukkan kecenderungan sentimennya.', true)}
			<RegionMap
				regions={featureMapRegions}
				reveal
				label="Contoh peta sentimen: beberapa daerah positif, beberapa negatif, dua data kurang"
				class="my-auto py-6"
			/>
			<div class="flex flex-wrap gap-2">
				<SentimentChip kind="pos" /><SentimentChip kind="neu" /><SentimentChip kind="neg" /><SentimentChip kind="nodata" />
			</div>
		</article>

		<article class="{card} md:col-span-5">
			{@render title('chart', 'Word Cloud')}
			<p class="sr-only">Kata yang sering muncul, makin besar makin sering.</p>
			<ul class="mt-3 grid justify-items-center font-bold">
				{#each cloudRows as row, r (r)}
					<li class="flex flex-wrap items-baseline justify-center gap-x-2.5">
						{#each row as w (w.text)}
							<span class="{wordSize[w.size]} {wordColor[w.sentiment]} leading-[1.3] tracking-[-0.01em]"
								>{w.text}</span
							>
						{/each}
					</li>
				{/each}
			</ul>
			<div class="mt-3 flex flex-wrap justify-center gap-2">
				<SentimentChip kind="pos" /><SentimentChip kind="neu" /><SentimentChip kind="neg" />
			</div>
		</article>

		<article class="{card} md:col-span-5">
			{@render title('sliders', 'Training', 'Pilih dataset, algoritma, dan preprocessing, lalu latih model.')}
			<ul class="mt-4 flex flex-wrap gap-2">
				{#each preprocessSteps as s (s)}
					<li class="rounded-full border border-line px-2.5 py-1 text-[11px] font-semibold">{s}</li>
				{/each}
			</ul>
			<p class="mt-5 text-center text-lg font-bold">
				kebanjiran <span class="mx-1 font-normal text-ink-muted" aria-label="menjadi">→</span>
				<span class="text-brand-ink">banjir</span>
			</p>
			<div
				role="progressbar"
				aria-label="Contoh progres training"
				aria-valuenow={trainingProgress}
				aria-valuemin="0"
				aria-valuemax="100"
				class="mt-3 h-1.5 overflow-hidden rounded-full bg-bg"
			>
				<div class="h-full rounded-full bg-brand" style:width="{trainingProgress}%"></div>
			</div>
		</article>

		<article class="{card} grid items-center gap-5 md:col-span-12 md:grid-cols-[1.3fr_auto_1.2fr]">
			{@render title('database', 'Model & Dataset', 'Bandingkan versi model dan kelola data yang Anda unggah.')}
			<ul class="flex gap-2" aria-label="Versi model">
				{#each modelVersions as v (v)}
					<li
						class="rounded-xl px-3.5 py-2 text-[13px] font-semibold {v === activeModel
							? 'bg-brand text-white shadow-neumorph-brand'
							: 'border border-line'}"
						aria-current={v === activeModel ? 'true' : undefined}
					>
						{v === activeModel ? `${v} · Aktif` : v}
					</li>
				{/each}
			</ul>
			<ul class="grid gap-2 font-mono text-[11px]">
				{#each datasets as d (d.file)}
					<li class="flex justify-between gap-4 rounded-lg bg-bg/70 px-3 py-2.5">
						<span class="truncate">{d.file}</span><span class="font-semibold">{formatNumber(d.rows)}</span>
					</li>
				{/each}
			</ul>
		</article>
	</div>
</section>
