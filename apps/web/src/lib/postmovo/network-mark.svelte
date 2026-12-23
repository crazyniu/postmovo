<script lang="ts">
	// PostMovo fork: a network's mark in the text colour. Upstream's icon set
	// draws nothing for YouTube (its brand guide sets a minimum size), which left
	// YouTube rows without a mark; here it gets the outline play button.
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { markFit } from '#lib/postmovo/mark-fit.ts';
	import { getPlatformKey } from '#lib/utils.ts';

	let { platform, class: className = 'size-4' }: { platform: string; class?: string } = $props();
	// Marks drawn as thin lines get the same extra weight as on the colour tiles.
	const line = $derived(markFit(platform).line);
</script>

{#if getPlatformKey(platform) === 'youtube'}
	<svg class={className} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
		<path
			d="M21.6 7.2a2.5 2.5 0 0 0-1.8-1.8C18.2 5 12 5 12 5s-6.2 0-7.8.4a2.5 2.5 0 0 0-1.8 1.8C2 8.8 2 12 2 12s0 3.2.4 4.8a2.5 2.5 0 0 0 1.8 1.8C5.8 19 12 19 12 19s6.2 0 7.8-.4a2.5 2.5 0 0 0 1.8-1.8c.4-1.6.4-4.8.4-4.8s0-3.2-.4-4.8zM10 15V9l5.2 3z"
		/>
	</svg>
{:else}
	<span
		class="contents"
		style:stroke={line ? 'currentColor' : undefined}
		style:stroke-width={line || undefined}
	>
		<PlatformIcon {platform} class="{className} overflow-visible" />
	</span>
{/if}
