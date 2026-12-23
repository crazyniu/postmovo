<script lang="ts">
	import { clientIconSrc } from './art';

	// An AI client's mark on a light tile, so dark and colour marks both read on the dark site.
	let { icon, size = 28, tile = true }: { icon: string; size?: number; tile?: boolean } = $props();
	// Codex's file brings its own white square, so its mark is already inset.
	const share = $derived(icon === 'codex' ? '100%' : '70%');
</script>

<span
	class="pm-aicon"
	data-tile={tile ? '' : undefined}
	style:width="{size}px"
	style:height="{size}px"
	style:--mark={share}
	aria-hidden="true"
>
	<img src={clientIconSrc(icon)} alt="" width={size} height={size} loading="lazy" />
</span>

<style>
	.pm-aicon {
		display: inline-grid;
		place-items: center;
		flex: none;
	}
	.pm-aicon[data-tile] {
		background: #fff;
		border-radius: 28%;
		box-shadow: 0 6px 16px -8px rgb(0 0 0 / 0.5);
	}
	.pm-aicon img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
	.pm-aicon[data-tile] img {
		width: var(--mark);
		height: var(--mark);
		border-radius: inherit;
	}
</style>
