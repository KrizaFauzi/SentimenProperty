<script lang="ts">
	// Logo PNG dipakai sebagai mask agar warnanya mengikuti token brand
	// (terang/gelap) tanpa dua file. Rasio asli 1622 × 326.
	// Di-import (bukan dari static/) agar nama filenya ber-hash dan ikut cache panjang.
	import logo from '#lib/assets/logo.png';

	let { class: cls = '' }: { class?: string } = $props();
</script>

<span role="img" aria-label="Sentimen Properti" class="logo inline-block bg-brand {cls}"
	style:--logo="url({logo})"
></span>

<style>
	.logo {
		aspect-ratio: 1622 / 326;
		mask: var(--logo) center / contain no-repeat;
	}
</style>
