<script lang="ts">
	import { classify, formatNumber, pct, total, wrapIndex } from '#lib/sentiment.js';
	import PillButton from '#lib/ui/PillButton.svelte';
	import SentimentChip from '#lib/ui/SentimentChip.svelte';
	import RegionMap from './RegionMap.svelte';
	import { regionMarkers, regions } from './sample-data';

	let { index = $bindable(0) }: { index?: number } = $props();

	const region = $derived(regions[index]);
	const kind = $derived(classify(region.counts));
	const n = $derived(total(region.counts));
	const stats = $derived([
		{ value: formatNumber(n), label: 'Teks' },
		{ value: pct(region.counts.pos, n), label: 'Positif' },
		{ value: pct(region.counts.neu, n), label: 'Netral' },
		{ value: pct(region.counts.neg, n), label: 'Negatif' }
	]);

	const go = (i: number) => (index = wrapIndex(i, regions.length));

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowLeft') go(index - 1);
		else if (e.key === 'ArrowRight') go(index + 1);
		else return;
		e.preventDefault();
	}
</script>

<section id="preview" aria-labelledby="preview-title" class="container-page scroll-mt-6 pt-14">
	<div class="flex flex-wrap items-start justify-between gap-4">
		<h2
			id="preview-title"
			class="text-[clamp(1.75rem,4vw,2.25rem)] leading-[1.1] font-bold tracking-[-0.03em]"
		>
			Suara warga.<br /><span class="text-brand-ink">Terbaca per daerah.</span>
		</h2>
		<p class="text-xs font-medium text-ink-muted">Data hanyalah contoh</p>
	</div>

	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		role="region"
		aria-roledescription="carousel"
		aria-label="Contoh sentimen per daerah"
		{onkeydown}
		class="mt-5"
	>
		<div
			class="grid overflow-hidden rounded-card border border-line bg-surface md:grid-cols-[7fr_5fr]"
		>
			<div class="flex items-center bg-bg/70 p-5 md:p-8">
				<RegionMap
					regions={regionMarkers}
					focus={region.id}
					label="Peta contoh, {region.name} disorot"
				/>
			</div>
			<div class="p-6 md:p-8" aria-live="polite">
				<SentimentChip {kind} />
				<h3 class="mt-3 text-[26px] leading-[30px] font-bold tracking-[-0.02em]">{region.name}</h3>
				<p class="mt-1 text-xs font-semibold">Aspek utama: {region.mainAspect}</p>
				<p class="mt-4 border-b border-line pb-4 text-[13px] text-ink-muted">
					Kata yang sering muncul: {region.topWords.join(' · ')}
				</p>
				<dl class="mt-4 grid grid-cols-3 gap-x-4 gap-y-3 border-b border-line pb-4">
					{#each stats as s (s.label)}
						<div class="flex flex-col-reverse gap-1">
							<dt class="text-[11px] text-ink-muted">{s.label}</dt>
							<dd class="font-mono text-[13px] font-semibold">{s.value}</dd>
						</div>
					{/each}
				</dl>
				<div class="mt-5 border-l-2 border-brand pl-3">
					<p class="text-[11px] text-ink-muted">Interpretasi</p>
					<p class="mt-1 text-[15px] leading-6 font-semibold">{region.interpretation}</p>
				</div>
			</div>
		</div>

		<div class="mt-5 flex items-center justify-center gap-5">
			<PillButton variant="ghost" icon="arrow-left" label="Daerah sebelumnya" onclick={() => go(index - 1)} />
			<div class="flex gap-1">
				{#each regions as r, i (r.name)}
					<button
						type="button"
						onclick={() => go(i)}
						aria-label="Tampilkan {r.name}"
						aria-current={i === index ? 'true' : undefined}
						class="grid size-6 place-items-center rounded-full"
					>
						<span
							class="size-2 rounded-full transition-colors {i === index
								? 'bg-brand'
								: 'bg-ink-muted/50'}"
						></span>
					</button>
				{/each}
			</div>
			<PillButton variant="ghost" icon="arrow-right" label="Daerah berikutnya" onclick={() => go(index + 1)} />
		</div>
	</div>
</section>
