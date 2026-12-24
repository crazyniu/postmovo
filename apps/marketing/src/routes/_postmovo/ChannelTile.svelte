<script lang="ts">
	import Store from '@lucide/svelte/icons/store';
	import { isBlackBrand, isColouredMark, markFit } from '#lib/postmovo/mark-fit.ts';
	import PlatformGlyph from '../_components/PlatformGlyph.svelte';
	import { channelColor } from './site';

	let {
		platform,
		size = 26,
		class: className = ''
	}: { platform: string; size?: number; class?: string } = $props();

	const fit = $derived(markFit(platform, size * markFit(platform).scale));
	// The site is dark, so a black brand's tile is white with a black mark.
	const inverted = $derived(isBlackBrand(platform));
</script>

<span
	class="pm-tile {className}"
	class:pm-tile-white={isColouredMark(platform)}
	style:width="{size}px"
	style:height="{size}px"
	style:background={inverted ? '#fff' : channelColor(platform)}
	style:color={inverted ? '#0a0a0a' : undefined}
	style:--mark="{fit.scale * 100}%"
	style:stroke={fit.line ? 'currentColor' : undefined}
	style:stroke-width={fit.line || undefined}
	aria-hidden="true"
>
	{#if platform === 'googlebusiness'}
		<Store class="pm-tile-glyph" style="fill:none" strokeWidth={2.3} />
	{:else}
		<PlatformGlyph {platform} class="pm-tile-glyph" />
	{/if}
</span>
