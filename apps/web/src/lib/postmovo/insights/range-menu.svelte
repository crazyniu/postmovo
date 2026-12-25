<script lang="ts">
	// The days the page is about: the usual ranges, or two dates.
	import DateField from '../kit/date-field.svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Label } from '@openpost/ui/components/label';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { insightsRanges, type RangeSelection } from './insights.ts';
	import { rangeWord } from './metrics.ts';

	let {
		selection,
		label,
		days,
		today,
		onpick
	}: {
		selection: RangeSelection;
		/** What the button says: the range's name, or its dates. */
		label: string;
		/** The days on screen, to start a range of one's own from. */
		days: { start: string; end: string } | null;
		today: () => string;
		onpick: (selection: RangeSelection) => void;
	} = $props();

	const uid = $props.id();
	let open = $state(false);
	let from = $state('');
	let to = $state('');
	const valid = $derived(Boolean(from && to && from <= to && to <= today()));
	function openChange(next: boolean) {
		if (next) {
			from = selection.from || days?.start || '';
			to = selection.to || days?.end || today();
		}
		open = next;
	}
	function pick(next: RangeSelection) {
		open = false;
		onpick(next);
	}
</script>

<Popover.Root {open} onOpenChange={openChange}>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="outline"
				aria-label="{m.analytics_range_label()}: {label}"
				data-testid="insights-range"
			>
				<ThemeIcon role="calendar" class="size-4" />{label}
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" class="w-64 p-1">
		<ul>
			{#each insightsRanges as range (range)}
				<li>
					<Button
						variant="ghost"
						class="w-full justify-start"
						aria-current={selection.range === range}
						onclick={() => pick({ range, from: '', to: '' })}
					>
						<span class="flex-1 text-start">{rangeWord(range)}</span>
						{#if selection.range === range}<ThemeIcon role="check" class="size-4" />{/if}
					</Button>
				</li>
			{/each}
		</ul>
		<form
			class="mt-1 grid gap-2 border-t p-2"
			onsubmit={(event) => {
				event.preventDefault();
				if (valid) pick({ range: 'custom', from, to });
			}}
		>
			<div class="grid gap-1.5">
				<Label for="{uid}-from">{m.common_from()}</Label>
				<DateField id="{uid}-from" bind:value={from} max={to || today()} />
			</div>
			<div class="grid gap-1.5">
				<Label for="{uid}-to">{m.media_to()}</Label>
				<DateField id="{uid}-to" bind:value={to} min={from} max={today()} />
			</div>
			{#if from && to && !valid}
				<p class="text-destructive">{m.analytics_range_invalid()}</p>
			{/if}
			<Button type="submit" variant="outline" disabled={!valid}>{m.media_apply()}</Button>
		</form>
	</Popover.Content>
</Popover.Root>
