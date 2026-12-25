<script module lang="ts">
	/** How a post leaves the composer; empty until the author chose. */
	export type PostTiming = 'schedule' | 'now' | 'queue' | 'draft' | '';
</script>

<script lang="ts">
	// When the post goes out: at a time, at once, in the channels' queues, or not yet.
	import type { Snippet } from 'svelte';
	import type { CalendarDate } from '@internationalized/date';
	import * as Field from '@openpost/ui/components/field';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import ChoiceBar from '../kit/choice-bar.svelte';
	import DateTimeField from '../kit/date-time-field.svelte';
	import FormSection from '../kit/form-section.svelte';

	interface Props {
		timing: PostTiming;
		date: CalendarDate | undefined;
		time: string | null;
		timeZone: string;
		weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6;
		/** When the queue would send the post. */
		queueNote?: string;
		error?: string;
		disabled?: boolean;
		pickerOpen?: boolean;
		onTiming: (timing: Exclude<PostTiming, ''>) => void;
		onDate: (date: CalendarDate | undefined, time: string | null) => void;
		onTimeZone: (timeZone: string) => void;
		/** Below the time: times of single accounts. */
		children?: Snippet;
	}

	let {
		timing,
		date,
		time,
		timeZone,
		weekStartsOn,
		queueNote = '',
		error = '',
		disabled = false,
		pickerOpen = $bindable(false),
		onTiming,
		onDate,
		onTimeZone,
		children
	}: Props = $props();

	const id = $props.id();
	/** Brings what was just opened into view in the scrolling form. */
	const reveal = (node: HTMLElement) => node.scrollIntoView({ block: 'nearest' });
	/** The date picker was closed without a date. */
	let passed = $state(false);
	const missing = $derived(timing === 'schedule' && !date && passed && !pickerOpen);
	const problem = $derived(error || (missing ? m.postmovo_submit_pick_time() : ''));
	const ways = $derived([
		{ value: 'schedule' as const, label: m.compose_schedule() },
		{ value: 'now' as const, label: m.postmovo_when_now() },
		{ value: 'queue' as const, label: m.postmovo_when_queue() },
		{ value: 'draft' as const, label: m.activity_status_draft() }
	]);
</script>

<div class="grid gap-3" id="composer-when" data-testid="composer-when">
	<FormSection label={m.postmovo_when_title()}>
		<ChoiceBar
			value={timing}
			options={ways}
			label={m.postmovo_when_title()}
			{disabled}
			onpick={(next) => {
				passed = false;
				onTiming(next);
			}}
			testId="composer-when-choice"
		/>
		{#if timing === 'queue' && queueNote}
			<p class="text-muted-foreground">{queueNote}</p>
		{/if}
	</FormSection>
	{#if timing === 'schedule' || timing === 'draft'}
		<div class="grid scroll-mb-3 grid-cols-2 gap-3" {@attach reveal}>
			<Field.Root>
				<Field.Label for="{id}-date"
					>{m.postmovo_when_date()}{#if timing === 'draft'}<span
							class="font-normal text-muted-foreground">{m.postmovo_when_optional()}</span
						>{/if}</Field.Label
				>
				<DateTimeField
					id="{id}-date"
					{date}
					{time}
					{timeZone}
					{weekStartsOn}
					{disabled}
					invalid={Boolean(problem)}
					bind:open={
						() => pickerOpen,
						(open) => {
							pickerOpen = open;
							passed = !open;
						}
					}
					onchange={onDate}
				/>
			</Field.Root>
			<Field.Root>
				<Field.Label for="{id}-zone">{m.common_timezone()}</Field.Label>
				<TimezoneSelect id="{id}-zone" value={timeZone} {disabled} onchange={onTimeZone} />
			</Field.Root>
		</div>
		{#if problem}<Field.Error>{problem}</Field.Error>{/if}
		{@render children?.()}
	{/if}
</div>
