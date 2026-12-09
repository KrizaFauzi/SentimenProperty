<script lang="ts">
	import { links } from '#lib/links.js';
	import PillButton from '#lib/ui/PillButton.svelte';
	import SectionHeader from './SectionHeader.svelte';
	import { steps, tokenPairs } from './sample-data';

	const card = 'rounded-card border border-line bg-surface p-6';
</script>

<section aria-labelledby="cara-kerja-title" id="cara-kerja" class="container-page scroll-mt-6 pt-20">
	<SectionHeader id="cara-kerja-title" label="Cara kerja" title="Dari teks mentah ke keputusan" />

	<ol class="mt-6 grid grid-cols-2 gap-3 sm:gap-5 lg:grid-cols-4">
		{#each steps as s, i (s.title)}
			<li class={card}>
				<p class="text-[44px] leading-[48px] font-bold text-brand-ink" aria-hidden="true">{i + 1}</p>
				<h3 class="mt-6 text-[15px] font-bold">{s.title}</h3>
				<p class="mt-2 text-[13px] leading-5 text-ink-muted">{s.body}</p>
			</li>
		{/each}
	</ol>

	<div class="mt-5 grid gap-5 md:grid-cols-12">
		<article class="{card} md:col-span-7">
			<h3 class="text-lg font-bold tracking-[-0.01em]">Hasilnya bisa diperiksa</h3>
			<p class="mt-3 text-[13px] text-ink-muted">
				Anda melihat kata mana yang berubah, bukan hanya skor akhirnya.
			</p>
			<ul class="mt-4 flex flex-wrap gap-2 font-mono text-[11px]">
				{#each tokenPairs as t (t.raw)}
					{@const changed = t.raw !== t.clean}
					<li
						class="grid gap-0.5 rounded-lg border px-2.5 py-1.5 text-center {changed
							? 'border-brand bg-brand-tint'
							: 'border-line'}"
					>
						<span class="text-ink-muted">{t.raw}</span>
						<span class="font-semibold">
							{#if changed}<span class="sr-only">menjadi </span>{/if}{t.clean}
						</span>
					</li>
				{/each}
			</ul>
		</article>

		<article class="{card} md:col-span-5">
			<h3 class="text-lg font-bold tracking-[-0.01em]">Mulai dari data yang Anda punya</h3>
			<p class="mt-3 max-w-[40ch] text-[13px] leading-5 text-ink-muted">
				Skor adalah perkiraan, selalu ditampilkan bersama periode dan jumlah teksnya.
			</p>
			<PillButton href={links.uploadDataset} icon="upload" class="mt-5">Unggah dataset</PillButton>
		</article>
	</div>
</section>
