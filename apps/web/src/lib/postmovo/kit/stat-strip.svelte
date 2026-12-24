<script lang="ts">
	// A row of numbers in one frame: the name, the number, how it moved.
	import { Badge } from '@openpost/ui/components/badge';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import type { Stat } from './stats.ts';

	let { stats, testId }: { stats: readonly Stat[]; testId?: string } = $props();
</script>

{#snippet value(stat: Stat)}
	{#if stat.platform}
		<PlatformTile platform={stat.platform} glyph={13} class="size-5 rounded-sm" />
	{/if}
	{#if stat.value}
		<span data-slot="stat-value">{stat.value}</span>
	{:else}
		<span data-slot="stat-value" data-empty title={m.common_not_available()}>
			<span aria-hidden="true">–</span><span class="sr-only">{m.common_not_available()}</span>
		</span>
	{/if}
{/snippet}

<dl data-slot="stat-strip" data-testid={testId}>
	{#each stats as stat (stat.id)}
		<div data-slot="stat" data-testid={testId && `${testId}-${stat.id}`}>
			<dt>{stat.label}</dt>
			<dd>
				{#if stat.onopen}
					<button type="button" onclick={stat.onopen}>{@render value(stat)}</button>
				{:else}
					{@render value(stat)}
				{/if}
				{#if stat.change}
					<Badge tone={stat.change.tone} title={stat.change.title}>{stat.change.text}</Badge>
				{/if}
			</dd>
			{#if stat.note}<dd data-slot="stat-note">{stat.note}</dd>{/if}
		</div>
	{/each}
</dl>
