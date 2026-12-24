<script lang="ts">
	// A day and a time on one button. The month and the year are menus, days
	// that are over cannot be picked, and the time stands under the days.
	import { type CalendarDate, today } from '@internationalized/date';
	import { Button } from '@openpost/ui/components/button';
	import { Calendar } from '@openpost/ui/components/calendar';
	import { Input } from '@openpost/ui/components/input';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatWallClockTime } from '#lib/relative-time.ts';

	let {
		id,
		date,
		time,
		timeZone,
		weekStartsOn,
		disabled = false,
		open = $bindable(false),
		onchange
	}: {
		id?: string;
		date: CalendarDate | undefined;
		/** Hours and minutes, such as "09:00". */
		time: string | null;
		/** The zone that says which day it is. */
		timeZone: string;
		weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6;
		disabled?: boolean;
		open?: boolean;
		onchange: (date: CalendarDate | undefined, time: string | null) => void;
	} = $props();

	const firstDay = $derived(today(timeZone));
	const usualTime = '09:00';
	const label = $derived.by(() => {
		if (!date) return m.postmovo_when_pick_date();
		const day = new Intl.DateTimeFormat(getLocaleTag(), {
			weekday: 'short',
			month: 'short',
			day: 'numeric',
			year: date.year === firstDay.year ? undefined : 'numeric',
			timeZone: 'UTC'
		}).format(date.toDate('UTC'));
		return time ? `${day}, ${formatWallClockTime(time)}` : day;
	});

	// A day picked first gets a time that is still ahead.
	function timeFor(day: CalendarDate): string {
		if (time) return time;
		if (day.compare(firstDay) > 0) return usualTime;
		const hour = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', hourCycle: 'h23', timeZone });
		const next = Math.min(23, Number(hour.format(new Date())) + 1);
		return next <= 9 ? usualTime : `${String(next).padStart(2, '0')}:00`;
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				{id}
				variant="outline"
				class="w-full justify-start"
				{disabled}
				data-testid="date-time-field"
			>
				<ThemeIcon role="calendar" class="size-4" />
				<span class={['min-w-0 flex-1 truncate text-start', !date && 'text-muted-foreground']}
					>{label}</span
				>
				<ThemeIcon role="chevron-down" class="size-4" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" class="w-72 gap-0 p-0">
		<Calendar
			type="single"
			captionLayout="dropdown"
			class="w-full [--cell-size:2.35rem]"
			locale={getLocaleTag()}
			{weekStartsOn}
			minValue={firstDay}
			value={date}
			placeholder={date ?? firstDay}
			onValueChange={(next) => {
				const day = next && 'calendar' in next ? firstDay.set(next) : undefined;
				if (day) onchange(day, timeFor(day));
			}}
		/>
		<div class="flex items-center gap-2 border-t p-2">
			<label class="flex flex-1 items-center gap-2">
				<span class="text-muted-foreground">{m.batch_time()}</span>
				<Input
					type="time"
					class="flex-1"
					value={time ?? ''}
					oninput={(event) =>
						onchange(date ?? firstDay, event.currentTarget.value || (date ? time : null))}
					data-testid="date-time-field-time"
				/>
			</label>
			<Button variant="outline" onclick={() => (open = false)}>{m.common_done()}</Button>
		</div>
	</Popover.Content>
</Popover.Root>
