<script lang="ts">
	import { dashboardLinks, helpLinks, legalLinks } from '#lib/links.js';
	import Logo from '#lib/ui/Logo.svelte';
	import SentimentChip from '#lib/ui/SentimentChip.svelte';

	const card = 'rounded-card border border-line bg-surface p-6';
	const heading = 'text-[10px] font-semibold tracking-[0.16em] text-ink-muted uppercase';
</script>

<footer id="kontak" class="container-page mt-24 scroll-mt-6 pb-8">
	<div class="grid gap-5 border-t-2 border-ink pt-5 md:grid-cols-12">
		<div class="{card} md:col-span-5">
			<Logo class="-ml-2 h-11" />
			<p class="mt-5 max-w-[46ch] text-[13px] leading-5">
				Membaca perkiraan sentimen daerah dari teks berbahasa Indonesia, untuk keputusan properti
				dan tanah.
			</p>
			<div class="mt-3 flex flex-wrap gap-2">
				<SentimentChip kind="neg" /><SentimentChip kind="neu" /><SentimentChip kind="pos" />
			</div>
		</div>
		<nav aria-labelledby="footer-menu" class="{card} md:col-span-3">
			<h2 id="footer-menu" class={heading}>Menu</h2>
			<ul class="mt-4 grid gap-3.5 text-[13px] font-semibold">
				{#each dashboardLinks as l (l.label)}<li><a href={l.href} class="hover:text-brand-ink">{l.label}</a></li>{/each}
			</ul>
		</nav>
		<nav aria-labelledby="footer-help" class="{card} md:col-span-4">
			<h2 id="footer-help" class={heading}>Bantuan</h2>
			<ul class="mt-4 grid gap-3.5 text-[13px] font-semibold">
				{#each helpLinks as l (l.label)}<li><a href={l.href} class="hover:text-brand-ink">{l.label}</a></li>{/each}
			</ul>
		</nav>
		<address class="{card} not-italic md:col-span-7">
			<h2 class={heading}>Kontak</h2>
			<p class="mt-4 text-[13px] font-bold">PT Sieto Utama</p>
			<p class="mt-3 text-[13px]">
				Jl. Kenjeran No.193 A, Gading, Kec. Tambaksari, Surabaya, Jawa Timur 60134
			</p>
			<a class="mt-3 inline-block text-[13px] hover:text-brand-ink" href="mailto:erakita.ind@gmail.com"
				>erakita.ind@gmail.com</a
			>
		</address>
		<p class="{card} flex items-center text-[11px] leading-4 text-ink-muted md:col-span-5">
			Skor adalah perkiraan dari teks yang terkumpul, bukan penilaian resmi tentang suatu daerah.
			Selalu periksa periode dan jumlah sampel sebelum mengambil keputusan.
		</p>
	</div>
	<div class="mt-5 flex flex-wrap items-center justify-between gap-3 text-[11px]">
		<p class="text-ink-muted">© 2026 PT Sieto Utama. Hak cipta dilindungi.</p>
		<ul class="flex gap-5 font-semibold">
			{#each legalLinks as l (l.label)}<li><a href={l.href} class="hover:text-brand-ink">{l.label}</a></li>{/each}
		</ul>
	</div>
</footer>
