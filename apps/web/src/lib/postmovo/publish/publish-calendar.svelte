<script lang="ts">
	// PostMovo fork: Buffer's Publish calendar. A week of hour rows or a month
	// in the workspace time zone with each channel's queued, published and
	// failed posts as cards with their video frame. A click opens the post's
	// preview, an empty future hour opens the composer at that time, and a
	// queued post drags to another day and quarter hour.
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		analyticsOverviewQueryOptions,
		schedulingPublicationsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { CalendarDate } from '@internationalized/date';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { workspaceScheduleMoveToDate } from '#lib/components/compose/schedule-timezone.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { schedulingQueryAPI } from '#lib/query/scheduling.ts';
	import { showToast } from '#lib/toast.ts';
	import { rescheduleVariant } from './api.ts';
	import CalendarCard from './calendar-card.svelte';
	import CalendarPostPreview, { type PostNumbers } from './calendar-post-preview.svelte';
	import {
		addDays,
		calendarDays,
		calendarEntries,
		hourInZone,
		quarterFromOffset,
		renditionTitle,
		shiftAnchor,
		zonedDayStart,
		zonedInstant,
		type CalendarFilter,
		type CalendarMode,
		type CalendarPost
	} from './calendar.ts';
	import { dayInZone, postText, timeInZone, type Publication, type Rendition } from './queue.ts';

	let {
		workspaceId,
		timeZone,
		weekStartsOn,
		channel,
		canEdit,
		accountByID,
		channelName,
		formatTime,
		onNewPost,
		postActions,
		toolbarEnd
	}: {
		workspaceId: string;
		timeZone: string;
		weekStartsOn: number;
		channel: string;
		canEdit: boolean;
		accountByID: Map<string, SocialAccount>;
		channelName: (account: SocialAccount | undefined, platform?: string) => string;
		formatTime: (at: string) => string;
		onNewPost: (event: MouseEvent) => void;
		postActions: Snippet<[CalendarPost, () => void]>;
		toolbarEnd?: Snippet;
	} = $props();

	const monthCellLimit = 3;
	const hourCellLimit = 3;
	const hours = Array.from({ length: 24 }, (_, hour) => hour);

	let now = $state(Date.now());
	$effect(() => {
		const clock = setInterval(() => (now = Date.now()), 60_000);
		return () => clearInterval(clock);
	});
	const today = $derived(dayInZone(new Date(now), timeZone));
	const nowHour = $derived(hourInZone(new Date(now).toISOString(), timeZone));
	const nowMinute = $derived(Number(timeInZone(new Date(now).toISOString(), timeZone).slice(3)));
	const mode = $derived<CalendarMode>(
		page.url.searchParams.get('range') === 'month' ? 'month' : 'week'
	);
	const status = $derived<CalendarFilter>(
		(['queued', 'draft', 'published', 'failed'] as const).find(
			(value) => value === page.url.searchParams.get('posts')
		) ?? 'all'
	);
	const requestedDay = $derived(page.url.searchParams.get('date') ?? '');
	const anchor = $derived(/^\d{4}-\d{2}-\d{2}$/.test(requestedDay) ? requestedDay : today);
	const days = $derived(calendarDays(anchor, mode, weekStartsOn));
	// Phones show one day of the week at a time, picked from a strip of days.
	const narrow = new MediaQuery('(max-width: 639px)');
	const columns = $derived(narrow.current ? [anchor] : days);
	const gridColumns = $derived(
		narrow.current
			? 'grid-cols-[3.25rem_minmax(0,1fr)]'
			: 'grid-cols-[3.5rem_repeat(7,minmax(0,1fr))]'
	);
	const rangeFrom = $derived(zonedDayStart(days[0], timeZone).toISOString());
	const rangeBefore = $derived(
		zonedDayStart(addDays(days.at(-1) ?? anchor, 1), timeZone).toISOString()
	);

	const publicationsQuery = createQuery(() =>
		schedulingPublicationsQueryOptions(schedulingQueryAPI, workspaceId, {
			calendarFrom: rangeFrom,
			calendarBefore: rangeBefore,
			limit: 200,
			allPages: true
		})
	);
	const entries = $derived(
		calendarEntries<Rendition, Publication>({
			publications: publicationsQuery.data ?? [],
			slots: [],
			timeZone,
			channel,
			status
		})
	);
	const posts = (day: string) =>
		(entries.get(day) ?? []).filter((entry): entry is CalendarPost => entry.kind === 'post');

	// Sent posts show their numbers from Insights, read for the days on screen.
	const hasSent = $derived(
		[...entries.values()].some((list) =>
			list.some((entry) => entry.kind === 'post' && entry.status === 'published')
		)
	);
	const numbersQuery = createInfiniteQuery(() => ({
		...analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			days: 0,
			from: days[0],
			to: days.at(-1) ?? anchor,
			accountId: channel,
			sort: 'newest',
			limit: 100
		}),
		enabled: Boolean(workspaceId) && hasSent
	}));
	const numbers = $derived.by(() => {
		const byRendition = new Map<string, PostNumbers>();
		for (const part of numbersQuery.data?.pages ?? []) {
			for (const content of part.content ?? []) {
				if (!content.rendition_id) continue;
				byRendition.set(content.rendition_id, {
					views: content.metrics?.views,
					likes: content.metrics?.likes,
					comments: content.metrics?.comments
				});
			}
		}
		return byRendition;
	});

	function setParams(changes: Record<string, string>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}
	function setView(next: { date?: string; range?: CalendarMode }) {
		const date = next.date ?? anchor;
		const range = next.range ?? mode;
		setParams({ date: date === today ? '' : date, range: range === 'week' ? '' : range });
	}

	const dayNumber = (day: string) => Number(day.slice(8));
	function weekday(day: string, style: 'narrow' | 'short' | 'long' = 'short') {
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
			weekday: style,
			timeZone: 'UTC'
		});
	}
	const rangeLabel = $derived(
		new Date(`${anchor.slice(0, 8)}15T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
			month: 'long',
			year: 'numeric',
			timeZone: 'UTC'
		})
	);
	function hourLabel(hour: number) {
		return new Date(Date.UTC(2026, 0, 1, hour)).toLocaleTimeString(getLocaleTag(), {
			hour: 'numeric',
			timeZone: 'UTC'
		});
	}
	function slotLabel(at: Date) {
		return at.toLocaleString(getLocaleTag(), {
			weekday: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	function whenLabel(item: CalendarPost) {
		return new Date(item.at).toLocaleString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}

	// An empty future hour opens the composer there, for the channel in view.
	const isPast = (day: string, hour: number) => day < today || (day === today && hour < nowHour);
	function newPostHrefAt(day: string, hour: number | null) {
		let time = hour === null ? '' : `${String(hour).padStart(2, '0')}:00`;
		if (day === today && (hour === null || hour === nowHour)) {
			const next = Math.min(23 * 60 + 45, nowHour * 60 + Math.ceil((nowMinute + 1) / 15) * 15);
			time = `${String(Math.floor(next / 60)).padStart(2, '0')}:${String(next % 60).padStart(2, '0')}`;
		}
		const params = new URLSearchParams({ date: day });
		if (time) params.set('time', time);
		if (channel) params.set('account_ids', channel);
		return resolveAppPath(`/?${params.toString()}`);
	}

	// The week opens on the current hour, or on the first post of another week.
	let scroller = $state<HTMLElement>();
	let scrolledFor = '';
	$effect(() => {
		if (mode !== 'week' || !scroller || publicationsQuery.isPending) return;
		const key = `${days[0]}:${narrow.current ? anchor : ''}`;
		if (scrolledFor === key) return;
		scrolledFor = key;
		let hour = columns.includes(today) ? Math.max(0, nowHour - 1) : 8;
		if (!columns.includes(today)) {
			const first = columns
				.flatMap((day) => posts(day))
				.map((item) => hourInZone(item.at, timeZone))
				.sort((left, right) => left - right)[0];
			if (first !== undefined) hour = Math.max(0, first - 1);
		}
		const row = scroller.querySelector<HTMLElement>(`[data-hour="${hour}"]`);
		const header = scroller.querySelector<HTMLElement>('[data-calendar-header]');
		if (!row) return;
		scroller.scrollTop +=
			row.getBoundingClientRect().top -
			scroller.getBoundingClientRect().top -
			(header?.offsetHeight ?? 0);
	});

	// Drag to change the day and time. Queued posts and dated drafts move, and
	// only forward.
	let dragging = $state.raw<CalendarPost>();
	let dropCell = $state('');
	let dropQuarter = $state(0);
	let moving = $state('');
	const movable = (item: CalendarPost) =>
		canEdit && (item.status === 'queued' || item.status === 'draft') && !moving;
	function startDrag(event: DragEvent, item: CalendarPost) {
		openKey = '';
		dragging = item;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', item.key);
		}
	}
	function endDrag() {
		dragging = undefined;
		dropCell = '';
	}
	function hourTarget(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		const rect = cell.getBoundingClientRect();
		const quarter = quarterFromOffset(event.clientY - rect.top, rect.height);
		return { quarter, at: zonedInstant(day, hour * 60 + quarter * 15, timeZone) };
	}
	function overHour(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		if (!dragging) return;
		const { quarter, at } = hourTarget(event, cell, day, hour);
		if (at.getTime() <= Date.now()) {
			if (dropCell === `${day}:${hour}`) dropCell = '';
			return;
		}
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		dropCell = `${day}:${hour}`;
		dropQuarter = quarter;
	}
	function dropHour(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		const item = dragging;
		if (!item) return;
		const { at } = hourTarget(event, cell, day, hour);
		endDrag();
		if (at.getTime() <= Date.now()) return;
		event.preventDefault();
		void move(item, at.toISOString());
	}
	function monthTarget(item: CalendarPost, day: string) {
		const [year, month, date] = day.split('-').map(Number);
		return workspaceScheduleMoveToDate(item.at, new CalendarDate(year, month, date), timeZone);
	}
	function overDay(event: DragEvent, day: string) {
		if (!dragging) return;
		const at = monthTarget(dragging, day);
		if (!at || Date.parse(at) <= Date.now()) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		dropCell = day;
	}
	function dropDay(event: DragEvent, day: string) {
		const item = dragging;
		if (!item) return;
		const at = monthTarget(item, day);
		endDrag();
		if (!at || Date.parse(at) <= Date.now()) return;
		event.preventDefault();
		void move(item, at);
	}
	function leaveCell(event: DragEvent, cell: HTMLElement, key: string) {
		if (event.relatedTarget instanceof Node && cell.contains(event.relatedTarget)) return;
		if (dropCell === key) dropCell = '';
	}
	async function move(item: CalendarPost, at: string, undo = false) {
		if (at === item.at) return;
		moving = item.key;
		try {
			const saved = await rescheduleVariant(item.publication, item.rendition.id, at);
			const title =
				renditionTitle(item.rendition) ||
				postText(item.publication, item.rendition) ||
				m.common_untitled_post();
			const date = new Date(at).toLocaleString(getLocaleTag(), {
				dateStyle: 'medium',
				timeStyle: 'short',
				timeZone
			});
			showToast(
				m.calendar_rescheduled({
					title: title.length > 40 ? `${title.slice(0, 40)}…` : title,
					date
				}),
				'success',
				undo
					? undefined
					: {
							actionLabel: m.common_undo(),
							onAction: () => void move({ ...item, at, publication: saved }, item.at, true)
						}
			);
		} catch (error) {
			showToast(toUserMessage(error, m.calendar_reschedule_failed()), 'error');
		} finally {
			moving = '';
		}
	}

	let openKey = $state('');
	let expanded = $state<string[]>([]);
	const inMonth = (day: string) => day.slice(0, 7) === anchor.slice(0, 7);
	const statusOptions = [
		{ id: 'all', label: m.common_all_posts },
		{ id: 'queued', label: m.postmovo_publish_queue },
		{ id: 'draft', label: m.common_drafts },
		{ id: 'published', label: m.messages_sent_status },
		{ id: 'failed', label: m.activity_tab_failed }
	] as const;
	const statusLabel = $derived(statusOptions.find((option) => option.id === status)?.label() ?? '');
</script>

{#snippet card(item: CalendarPost, compact: boolean)}
	{@const account = accountByID.get(item.rendition.social_account_id)}
	{@const name = channelName(account, item.rendition.platform)}
	<Popover.Root
		open={openKey === item.key}
		onOpenChange={(open) => (openKey = open ? item.key : openKey === item.key ? '' : openKey)}
	>
		<Popover.Trigger>
			{#snippet child({ props })}
				<CalendarCard
					{item}
					channel={account}
					channelName={name}
					time={formatTime(item.at)}
					{compact}
					{...props}
					draggable={movable(item)}
					dragging={dragging?.key === item.key}
					busy={moving === item.key}
					ondragstart={(event) => (movable(item) ? startDrag(event, item) : event.preventDefault())}
					ondragend={endDrag}
				/>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content
			side="right"
			align="start"
			collisionPadding={12}
			class="w-[min(26rem,calc(100vw-1.5rem))] overflow-hidden p-0"
		>
			<CalendarPostPreview
				{item}
				channel={account}
				channelName={name}
				when={whenLabel(item)}
				numbers={item.status === 'published' ? numbers.get(item.rendition.id) : undefined}
			>
				{#snippet actions()}
					{@render postActions(item, () => (openKey = ''))}
				{/snippet}
			</CalendarPostPreview>
		</Popover.Content>
	</Popover.Root>
{/snippet}

<div class="flex flex-col gap-3" data-testid="publish-calendar">
	<div class="flex flex-wrap items-center gap-2">
		<div class="flex items-center">
			<Button
				variant="ghost"
				size="icon-sm"
				aria-label={mode === 'week' ? m.calendar_previous_week() : m.calendar_previous()}
				onclick={() => setView({ date: shiftAnchor(anchor, mode, -1) })}
				><ThemeIcon role="chevron-left" class="size-4" /></Button
			>
			<Button
				variant="ghost"
				size="icon-sm"
				aria-label={mode === 'week' ? m.calendar_next_week() : m.calendar_next()}
				onclick={() => setView({ date: shiftAnchor(anchor, mode, 1) })}
				><ThemeIcon role="chevron-right" class="size-4" /></Button
			>
		</div>
		<h2 class="text-base font-semibold" aria-live="polite">{rangeLabel}</h2>
		<Button variant="outline" size="sm" onclick={() => setView({ date: today })}
			>{m.common_today()}</Button
		>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm" data-testid="calendar-range"
						>{mode === 'week' ? m.calendar_week_view() : m.calendar_month_view()}<ThemeIcon
							role="chevron-down"
							class="size-4"
						/></Button
					>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start">
				<DropdownMenu.Item onSelect={() => setView({ range: 'week' })}
					>{m.calendar_week_view()}</DropdownMenu.Item
				>
				<DropdownMenu.Item onSelect={() => setView({ range: 'month' })}
					>{m.calendar_month_view()}</DropdownMenu.Item
				>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<div class="ms-auto flex flex-wrap items-center gap-1">
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="ghost" size="sm" data-testid="calendar-status"
							><ThemeIcon role="filter" class="size-4" />{statusLabel}<ThemeIcon
								role="chevron-down"
								class="size-4"
							/></Button
						>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					{#each statusOptions as option (option.id)}
						<DropdownMenu.Item
							onSelect={() => setParams({ posts: option.id === 'all' ? '' : option.id })}
							>{option.label()}</DropdownMenu.Item
						>
					{/each}
				</DropdownMenu.Content>
			</DropdownMenu.Root>
			{@render toolbarEnd?.()}
		</div>
	</div>

	{#if mode === 'week'}
		<div class="overflow-hidden rounded-xl border">
			<div
				bind:this={scroller}
				class="max-h-[calc(100dvh-16rem)] min-h-96 overflow-auto"
				data-testid="calendar-week"
			>
				<div class={narrow.current ? '' : 'min-w-[52rem]'}>
					{#if narrow.current}
						<div
							class="sticky top-0 z-20 grid grid-cols-7 gap-0.5 border-b bg-background p-1"
							data-calendar-header
						>
							{#each days as day (day)}
								<button
									type="button"
									class={[
										'flex flex-col items-center rounded-lg py-1.5 text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
										day === anchor
											? 'bg-primary text-primary-foreground'
											: day === today
												? 'text-primary'
												: 'text-muted-foreground hover:bg-muted'
									]}
									aria-pressed={day === anchor}
									aria-current={day === today ? 'date' : undefined}
									onclick={() => setView({ date: day })}
								>
									{weekday(day, 'narrow')}
									<span class="text-sm font-semibold tabular-nums">{dayNumber(day)}</span>
									<span
										class={[
											'size-1 rounded-full',
											posts(day).length > 0
												? day === anchor
													? 'bg-primary-foreground'
													: 'bg-primary'
												: 'bg-transparent'
										]}
										aria-hidden="true"
									></span>
								</button>
							{/each}
						</div>
					{:else}
						<div
							class="sticky top-0 z-20 grid grid-cols-[3.5rem_repeat(7,minmax(0,1fr))] border-b bg-background"
							data-calendar-header
						>
							<div></div>
							{#each days as day (day)}
								<div
									class={[
										'border-s px-2 py-2.5 text-center text-sm',
										day === today
											? 'font-medium text-primary shadow-[inset_0_-2px_0_var(--color-primary)]'
											: 'text-muted-foreground'
									]}
									aria-current={day === today ? 'date' : undefined}
								>
									{weekday(day)}
									<span
										class={[
											'ms-1 font-semibold tabular-nums',
											day === today ? 'text-primary' : 'text-foreground'
										]}>{dayNumber(day)}</span
									>
								</div>
							{/each}
						</div>
					{/if}
					{#each hours as hour (hour)}
						<div class={['grid border-b last:border-b-0', gridColumns]} data-hour={hour}>
							<div class="px-2 pt-1.5 text-end text-[11px] text-muted-foreground tabular-nums">
								{hourLabel(hour)}
							</div>
							{#each columns as day (day)}
								{@const key = `${day}:${hour}`}
								{@const items = posts(day).filter((item) => hourInZone(item.at, timeZone) === hour)}
								{@const open = expanded.includes(key) || items.length <= hourCellLimit}
								{@const shown = open ? items : items.slice(0, hourCellLimit - 1)}
								{@const past = isPast(day, hour)}
								<div
									class={[
										'group relative flex min-h-16 min-w-0 flex-col gap-1 border-s p-1',
										past ? 'bg-muted/50' : 'bg-background',
										dropCell === key && 'bg-primary/5 ring-2 ring-primary ring-inset'
									]}
									ondragover={(event) => overHour(event, event.currentTarget, day, hour)}
									ondragleave={(event) => leaveCell(event, event.currentTarget, key)}
									ondrop={(event) => dropHour(event, event.currentTarget, day, hour)}
									role="group"
									aria-label={`${weekday(day, 'long')} ${dayNumber(day)}, ${hourLabel(hour)}`}
									data-testid="calendar-hour"
								>
									{#if canEdit && !past && !dragging}
										<a
											href={newPostHrefAt(day, hour)}
											onclick={onNewPost}
											tabindex="-1"
											class="absolute inset-1 z-0 flex items-center justify-center gap-1 rounded-md border border-dashed border-primary/40 bg-primary/5 text-xs font-medium text-primary opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
											aria-label={m.postmovo_calendar_new_at({
												time: slotLabel(zonedInstant(day, hour * 60, timeZone))
											})}
											data-testid="calendar-new-at"
										>
											{#if items.length === 0}<ThemeIcon role="add" class="size-3.5" />{hourLabel(
													hour
												)}{/if}
										</a>
									{/if}
									{#if dropCell === key}
										<div class="pointer-events-none absolute inset-0 z-10 grid grid-rows-4">
											{#each [0, 1, 2, 3] as quarter (quarter)}
												<span
													class={[
														'border-t border-dashed border-primary/30 first:border-t-0',
														quarter === dropQuarter && 'bg-primary/15'
													]}
												></span>
											{/each}
										</div>
										<span
											class="pointer-events-none absolute start-1 -top-3 z-30 rounded-md bg-foreground px-1.5 py-0.5 text-xs font-semibold whitespace-nowrap text-background tabular-nums"
											>{slotLabel(zonedInstant(day, hour * 60 + dropQuarter * 15, timeZone))}</span
										>
									{/if}
									{#each shown as item (item.key)}
										<div class="relative z-[5] min-w-0">{@render card(item, false)}</div>
									{/each}
									{#if !open}
										<button
											type="button"
											class="relative z-[5] self-start rounded px-1 text-xs font-semibold text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
											onclick={() => (expanded = [...expanded, key])}
											>{m.scratchpad_more_day({ count: items.length - shown.length })}</button
										>
									{/if}
									{#if day === today && hour === nowHour}
										<div
											class="pointer-events-none absolute inset-x-0 z-[6] border-t-2 border-destructive before:absolute before:-start-1 before:-top-[5px] before:size-2 before:rounded-full before:bg-destructive"
											style:top={`${(nowMinute / 60) * 100}%`}
											aria-hidden="true"
										></div>
									{/if}
								</div>
							{/each}
						</div>
					{/each}
				</div>
			</div>
		</div>
	{:else}
		<div class="overflow-x-auto rounded-xl border">
			<div class="min-w-[44rem]">
				<div class="grid grid-cols-7 border-b" aria-hidden="true">
					{#each days.slice(0, 7) as day (day)}
						<div class="px-2 py-2 text-center text-xs font-medium text-muted-foreground">
							{weekday(day)}
						</div>
					{/each}
				</div>
				<ol class="grid grid-cols-7">
					{#each days as day (day)}
						{@const items = posts(day)}
						{@const past = day < today}
						<li
							class={[
								'group relative flex min-h-32 min-w-0 flex-col gap-1 border-e border-b p-1.5 [&:nth-child(7n)]:border-e-0',
								past || !inMonth(day) ? 'bg-muted/50' : 'bg-background',
								dropCell === day && 'bg-primary/5 ring-2 ring-primary ring-inset'
							]}
							ondragover={(event) => overDay(event, day)}
							ondragleave={(event) => leaveCell(event, event.currentTarget, day)}
							ondrop={(event) => dropDay(event, day)}
							data-testid="calendar-day"
						>
							<div class="flex items-center justify-between">
								<button
									type="button"
									class={[
										'flex h-6 min-w-6 items-center justify-center rounded-full px-1.5 text-xs font-semibold tabular-nums focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
										day === today
											? 'bg-primary text-primary-foreground'
											: inMonth(day)
												? 'text-foreground hover:bg-muted'
												: 'text-muted-foreground hover:bg-muted'
									]}
									aria-current={day === today ? 'date' : undefined}
									aria-label={m.calendar_week_view()}
									onclick={() => setView({ date: day, range: 'week' })}>{dayNumber(day)}</button
								>
								{#if canEdit && !past}
									<a
										href={newPostHrefAt(day, null)}
										onclick={onNewPost}
										class="flex size-6 items-center justify-center rounded-md bg-primary/10 text-primary opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
										aria-label={m.postmovo_calendar_new_on({
											day: `${weekday(day, 'long')} ${dayNumber(day)}`
										})}
										data-testid="calendar-new-on"
									>
										<ThemeIcon role="add" class="size-3.5" />
									</a>
								{/if}
							</div>
							{#each items.slice(0, monthCellLimit) as item (item.key)}
								{@render card(item, true)}
							{/each}
							{#if items.length > monthCellLimit}
								<button
									type="button"
									class="self-start rounded px-1 text-xs font-semibold text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
									onclick={() => setView({ date: day, range: 'week' })}
									>{m.scratchpad_more_day({ count: items.length - monthCellLimit })}</button
								>
							{/if}
						</li>
					{/each}
				</ol>
			</div>
		</div>
	{/if}
</div>
