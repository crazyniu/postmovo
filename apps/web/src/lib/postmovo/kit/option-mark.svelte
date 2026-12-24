<script lang="ts">
	// What stands before a choice's label: a network's mark or a colour.
	import PlatformTile from '../platform-tile.svelte';
	import type { PickOption } from './options.ts';

	let { option }: { option: PickOption } = $props();
</script>

{#if option.platform}
	<PlatformTile platform={option.platform} glyph={11} class="size-4 shrink-0 rounded-[3px]" />
{:else if option.color}
	<i class="size-2 shrink-0 rounded-full" style:background={option.color}></i>
{/if}
