<script lang="ts">
	// The networks a post goes to, as a row of small marks in a table.
	import { andMore } from '#lib/i18n.ts';
	import PlatformTile from '../platform-tile.svelte';

	let { channels }: { channels: readonly { id: string; platform: string; name: string }[] } =
		$props();

	const shown = 5;
</script>

<span class="flex items-center gap-1">
	{#each channels.slice(0, shown) as channel (channel.id)}
		<span title={channel.name}
			><PlatformTile platform={channel.platform} glyph={11} class="size-4.5 rounded-sm" /></span
		>
	{:else}–{/each}
	{#if channels.length > shown}
		<span class="text-muted-foreground tabular-nums">{andMore(channels.length - shown)}</span>
	{/if}
	<span class="sr-only">{channels.map((channel) => channel.name).join(', ')}</span>
</span>
