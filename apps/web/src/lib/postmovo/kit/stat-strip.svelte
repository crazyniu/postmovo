<script lang="ts">
	// A row of numbers in one frame: the name, the number, how it moved. With a
	// chart under it, a number is also the choice of what the chart draws.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { Badge } from '@openpost/ui/components/badge';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import type { Stat } from './stats.ts';

	let {
		stats,
		chosen,
		onchoose,
		chart,
		testId
	}: {
		stats: readonly Stat[];
		/** The number the chart draws. */
		chosen?: string;
		onchoose?: (id: string) => void;
		chart?: Snippet;
		testId?: string;
	} = $props();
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

<Card.Root data-slot="stat-frame">
	<dl data-slot="stat-strip" data-testid={testId}>
		{#each stats as stat (stat.id)}
			{@const choice = onchoose && !stat.fixed}
			<div
				data-slot="stat"
				data-choice={choice || undefined}
				data-chosen={(choice && stat.id === chosen) || undefined}
				data-testid={testId && `${testId}-${stat.id}`}
			>
				<dt>
					{#if stat.icon}<ThemeIcon role={stat.icon} class="size-3.5 shrink-0" />{/if}
					<span class="truncate">{stat.label}</span>
				</dt>
				<dd>
					{#if choice}
						<button
							type="button"
							aria-pressed={stat.id === chosen}
							onclick={() => onchoose(stat.id)}>{@render value(stat)}</button
						>
					{:else if stat.onopen}
						<button type="button" onclick={stat.onopen}>{@render value(stat)}</button>
					{:else}
						{@render value(stat)}
					{/if}
					{#if stat.change}
						<Badge variant={stat.change.tone} title={stat.change.title}>{stat.change.text}</Badge>
					{/if}
				</dd>
				{#if stat.note}<dd data-slot="stat-note">{stat.note}</dd>{/if}
			</div>
		{/each}
	</dl>
	{#if chart}<div data-slot="stat-chart">{@render chart()}</div>{/if}
</Card.Root>
