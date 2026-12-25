<script lang="ts">
	// A day, or a day and a time, on one button. The month and the year are
	// menus, and the time stands under the days. Days that are over cannot be
	// picked unless `min` says otherwise.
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
		start,
		min,
		max,
		withTime = true,
		clearable = false,
		placeholder,
		ariaLabel,
		invalid = false,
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
		/** The day it opens on while none is picked: today when left out. */
		start?: CalendarDate;
		/** The first day that can be picked: today when left out, null for any. */
		min?: CalendarDate | null;
		max?: CalendarDate;
		withTime?: boolean;
		/** Offers to take the date away again. */
		clearable?: boolean;
		placeholder?: string;
		/** The field's name where no label stands beside it; the date is added. */
		ariaLabel?: string;
		invalid?: boolean;
		disabled?: boolean;
		open?: boolean;
		onchange: (date: CalendarDate | undefined, time: string | null) => void;
	} = $props();

	const uid = $props.id();
	const firstDay = $derived(today(timeZone));
	const earliest = $derived(min === null ? undefined : (min ?? firstDay));
	const usualTime = '09:00';
	const label = $derived.by(() => {
		if (!date) return placeholder ?? m.postmovo_when_pick_date();
		const day = new Intl.DateTimeFormat(getLocaleTag(), {
			weekday: 'short',
			month: 'short',
			day: 'numeric',
			year: date.year === firstDay.year ? undefined : 'numeric',
			timeZone: 'UTC'
		}).format(date.toDate('UTC'));
		return withTime && time ? `${day}, ${formatWallClockTime(time)}` : day;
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
				aria-label={ariaLabel ? `${ariaLabel}: ${label}` : undefined}
				aria-describedby={ariaLabel || !date ? undefined : `${uid}-value`}
				aria-invalid={invalid || undefined}
				data-testid="date-time-field"
			>
				<ThemeIcon role="calendar" class="size-4" />
				<span
					id="{uid}-value"
					class={['min-w-0 flex-1 truncate text-start', !date && 'text-muted-foreground']}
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
			minValue={earliest}
			maxValue={max}
			value={date}
			placeholder={date ?? start ?? firstDay}
			onValueChange={(next) => {
				const day = next && 'calendar' in next ? firstDay.set(next) : undefined;
				if (!day) return;
				onchange(day, withTime ? timeFor(day) : null);
				if (!withTime) open = false;
			}}
		/>
		{#if withTime || (clearable && date)}
			<div class="flex items-center gap-2 border-t p-2">
				{#if withTime}
					<label class="flex flex-1 items-center gap-2">
						<span class="text-muted-foreground">{m.batch_time()}</span>
						<Input
							type="time"
							class="flex-1"
							value={time ?? usualTime}
							oninput={(event) =>
								onchange(
									date ?? start ?? firstDay,
									event.currentTarget.value || (date ? time : null)
								)}
							data-testid="date-time-field-time"
						/>
					</label>
				{/if}
				{#if clearable && date}
					<Button
						variant="ghost"
						onclick={() => {
							onchange(undefined, null);
							open = false;
						}}>{m.compose_clear()}</Button
					>
				{/if}
				{#if withTime}
					<Button variant="outline" onclick={() => (open = false)}>{m.common_done()}</Button>
				{/if}
			</div>
		{/if}
	</Popover.Content>
</Popover.Root>
