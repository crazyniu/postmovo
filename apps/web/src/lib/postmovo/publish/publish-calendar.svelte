<script lang="ts">
	// The Posts page's calendar, a month or a week of it. Every post stands at
	// its time with its networks and how it starts; resting the pointer on it
	// shows it larger, a click opens its details, and dragging moves it. The
	// drafts without a day wait in a list beside it.
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { schedulingPublicationsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { parseScheduleDateParam } from '#lib/components/compose/schedule-timezone.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { schedulingQueryAPI } from '#lib/query/scheduling.ts';
	import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';
	import Segmented from '../segmented.svelte';
	import CalendarDayDrawer from './calendar-day-drawer.svelte';
	import { createCalendarDays } from './calendar-days.ts';
	import CalendarEntry from './calendar-entry.svelte';
	import CalendarMonth from './calendar-month.svelte';
	import { CalendarMoves } from './calendar-moves.svelte.ts';
	import CalendarPeek from './calendar-peek.svelte';
	import CalendarUndated from './calendar-undated.svelte';
	import CalendarWeek from './calendar-week.svelte';
	import {
		addDays,
		calendarDays,
		calendarEntries,
		calendarGroupGone,
		calendarGroups,
		minutesInZone,
		monthWeeks,
		shiftAnchor,
		zonedDayStart,
		zonedInstant,
		type CalendarGroup,
		type CalendarMode
	} from './calendar.ts';
	import { renditionChannel } from './channel-name.ts';
	import { offNetworkStatus } from './network-deletion.ts';
	import type { PostCommands } from './post-commands.svelte.ts';
	import type { PostDates } from './post-dates.ts';
	import { awaitsVideoApproval } from './post-views.ts';
	import type { PostsFilter } from './posts-filter.svelte.ts';
	import { dayInZone, newPostHref, type Publication, type Rendition } from './queue.ts';
	import TimeZoneMenu from './time-zone-menu.svelte';
	import WeekStart from './week-start.svelte';

	let {
		workspaceId,
		timeZone,
		workspaceZone,
		weekStartsOn,
		filter,
		canEdit,
		accountByID,
		dates,
		undated,
		commands,
		onzone,
		onnew,
		onopen,
		dayCard
	}: {
		workspaceId: string;
		/** The zone the calendar shows. */
		timeZone: string;
		/** The zone the composer plans in. */
		workspaceZone: string;
		weekStartsOn: number;
		filter: PostsFilter;
		canEdit: boolean;
		accountByID: ReadonlyMap<string, SocialAccount>;
		dates: PostDates;
		/** Drafts with no day yet, already narrowed by the page's filters. */
		undated: readonly Publication[];
		commands: PostCommands;
		onzone: (zone: string) => void;
		onnew: (event: MouseEvent) => void;
		/** Opens a post's details. */
		onopen: (post: Publication) => void;
		/** One post in the day's drawer; its second argument opens the details. */
		dayCard: Snippet<[CalendarGroup, () => void]>;
	} = $props();

	let now = $state(new Date());
	$effect(() => {
		const clock = setInterval(() => (now = new Date()), 60_000);
		return () => clearInterval(clock);
	});
	const today = $derived(dayInZone(now, timeZone));
	const nowMinutes = $derived(minutesInZone(now.toISOString(), timeZone));
	const labels = createCalendarDays();

	// It opens in the view last picked in this browser.
	const rangeKey = 'postmovo.calendar.range';
	const mode = $derived<CalendarMode>(
		(page.url.searchParams.get('range') ?? readLocalStorage(rangeKey)) === 'week' ? 'week' : 'month'
	);
	const anchor = $derived(
		parseScheduleDateParam(page.url.searchParams.get('date'))?.toString() ?? today
	);
	const days = $derived.by(() => {
		const all = calendarDays(anchor, mode, weekStartsOn);
		return mode === 'month' ? monthWeeks(all, anchor) : all;
	});
	function show(next: { date?: string; range?: CalendarMode }) {
		const date = next.date ?? anchor;
		filter.set({ date: date === today ? '' : date, range: next.range ?? mode });
	}
	function chooseRange(range: CalendarMode) {
		writeLocalStorage(rangeKey, range);
		show({ range });
	}

	const publicationsQuery = createQuery(() =>
		schedulingPublicationsQueryOptions(schedulingQueryAPI, workspaceId, {
			calendarFrom: zonedDayStart(days[0], timeZone).toISOString(),
			calendarBefore: zonedDayStart(addDays(days.at(-1) ?? anchor, 1), timeZone).toISOString(),
			limit: 200,
			allPages: true
		})
	);
	// One entry per post and moment, with every network it reaches then.
	const entries = $derived(
		new Map(
			[
				...calendarEntries<Rendition, Publication>({
					publications: publicationsQuery.data ?? [],
					timeZone,
					matches: filter.matchesNetwork
				})
			].map(([day, list]) => [day, calendarGroups(list)])
		)
	);
	const posts = (day: string) => entries.get(day) ?? [];

	const moves = new CalendarMoves(() => ({ canEdit, timeZone, formatDateTime: dates.moment }));

	/** A new post at a minute of a day to come, on the account the page is narrowed to. */
	function newHref(day: string, minutes: number): string {
		if (!canEdit || day < today || (day === today && minutes + 30 <= nowMinutes)) return '';
		const next = Math.min(24 * 60 - 15, (Math.floor(nowMinutes / 15) + 1) * 15);
		const start = day === today ? Math.max(minutes, next) : minutes;
		const at = zonedInstant(day, start, timeZone).toISOString();
		const [only = '', ...others] = filter.accounts ?? [];
		return resolveAppPath(newPostHref({ at, accountId: others.length ? '' : only }, workspaceZone));
	}
	// A day without a time starts at nine.
	const newOnDay = (day: string) =>
		newHref(day, day === today ? Math.max(9 * 60, nowMinutes) : 9 * 60);

	const undatedKey = 'postmovo.calendar.no-date';
	let undatedOpen = $state(readLocalStorage(undatedKey) === '1');
	function showUndated(open: boolean) {
		undatedOpen = open;
		writeLocalStorage(undatedKey, open ? '1' : '0');
	}

	let drawerDay = $state('');
	let drawerOpen = $state(false);
	function openDay(day: string) {
		drawerDay = day;
		drawerOpen = true;
	}

	const namesOf = (item: CalendarGroup) =>
		item.renditions.map(
			(rendition) => renditionChannel(rendition, accountByID.get(rendition.social_account_id)).name
		);
	const states = {
		queued: m.activity_status_scheduled,
		draft: m.activity_status_draft,
		published: m.activity_status_published,
		failed: m.activity_status_failed
	} satisfies Record<CalendarGroup['status'], () => string>;
	const stateOf = (item: CalendarGroup) =>
		(calendarGroupGone(item) && offNetworkStatus(item.renditions)) ||
		(item.renditions.some(awaitsVideoApproval) && m.review_pending()) ||
		states[item.status]();

	// A larger look at the post the pointer rests on. Moving on to the next one
	// shows that at once.
	const peekDelay = 400;
	let peek = $state.raw<{ item: CalendarGroup; anchor: DOMRect }>();
	let peekTimer: ReturnType<typeof setTimeout> | undefined;
	let peekWarmUntil = 0;
	function showPeek(event: PointerEvent, item: CalendarGroup) {
		const card = event.currentTarget;
		if (event.pointerType !== 'mouse' || event.buttons || !(card instanceof HTMLElement)) return;
		clearTimeout(peekTimer);
		peekTimer = setTimeout(
			() => {
				if (card.isConnected && !moves.active)
					peek = { item, anchor: card.getBoundingClientRect() };
			},
			performance.now() < peekWarmUntil ? 60 : peekDelay
		);
	}
	function hidePeek() {
		clearTimeout(peekTimer);
		if (peek) peekWarmUntil = performance.now() + 300;
		peek = undefined;
	}
	$effect(() => () => clearTimeout(peekTimer));
</script>

<svelte:window onscrollcapture={hidePeek} />

{#snippet entry(item: CalendarGroup)}
	<CalendarEntry
		entry={item}
		look={mode === 'month' ? 'line' : 'card'}
		time={dates.time(item.at)}
		status={stateOf(item)}
		channelNames={namesOf(item)}
		busy={moves.busy === item.key || moves.entry?.key === item.key}
		draggable={moves.movable(item)}
		ondragstart={(event) => {
			hidePeek();
			if (moves.movable(item)) moves.start(event, { entry: item });
			else event.preventDefault();
		}}
		ondragend={() => moves.end()}
		onpointerenter={(event) => showPeek(event, item)}
		onpointerleave={hidePeek}
		onclick={() => {
			hidePeek();
			onopen(item.publication);
		}}
	/>
{/snippet}
{#snippet step(label: string, icon: 'chevron-left' | 'chevron-right', direction: -1 | 1)}
	<Button
		variant="ghost"
		size="icon"
		aria-label={label}
		title={label}
		onclick={() => show({ date: shiftAnchor(anchor, mode, direction) })}
		><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}

<div data-slot="page-stack" data-testid="publish-calendar" data-range={mode}>
	<Toolbar.Root>
		<Button variant="outline" onclick={() => show({ date: today })} data-testid="calendar-today"
			>{m.common_today()}</Button
		>
		<div class="flex">
			{@render step(
				mode === 'week' ? m.calendar_previous_week() : m.calendar_previous(),
				'chevron-left',
				-1
			)}
			{@render step(
				mode === 'week' ? m.calendar_next_week() : m.calendar_next(),
				'chevron-right',
				1
			)}
		</div>
		<h2 class="min-w-0 flex-1 truncate font-medium" aria-live="polite" data-testid="calendar-title">
			{mode === 'week' ? labels.range(days[0], days.at(-1) ?? anchor) : labels.month(anchor)}
		</h2>
		<TimeZoneMenu value={timeZone} {workspaceZone} onchange={onzone} />
		<Button
			variant="outline"
			aria-pressed={undatedOpen}
			onclick={() => showUndated(!undatedOpen)}
			data-testid="calendar-undated-toggle"
			>{m.postmovo_calendar_no_date()}
			<span class="text-muted-foreground tabular-nums">{undated.length}</span></Button
		>
		<Segmented
			label={m.image_editor_view()}
			named
			value={mode}
			options={[
				{ value: 'month', label: m.calendar_month_view() },
				{ value: 'week', label: m.calendar_week_view() }
			]}
			onchange={chooseRange}
			testid="calendar-range"
		/>
		<WeekStart />
	</Toolbar.Root>

	<div class="flex min-w-0 items-start gap-(--theme-page-gutter)">
		<div class="min-w-0 flex-1">
			{#if publicationsQuery.isError && !publicationsQuery.data}
				<InlineNotice tone="error" message={m.activity_failed_posts()}>
					{#snippet actions()}
						<Button
							variant="outline"
							size="sm"
							disabled={publicationsQuery.isFetching}
							onclick={() => void publicationsQuery.refetch()}>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{:else if mode === 'month'}
				<CalendarMonth
					{days}
					month={anchor.slice(0, 7)}
					{today}
					{labels}
					{posts}
					{moves}
					{entry}
					newHref={newOnDay}
					{onnew}
					onday={openDay}
				/>
			{:else}
				<CalendarWeek
					{days}
					{today}
					{nowMinutes}
					{timeZone}
					{labels}
					{posts}
					ready={!publicationsQuery.isPending}
					{moves}
					{entry}
					formatTime={dates.time}
					{newHref}
					{onnew}
					onday={openDay}
				/>
			{/if}
		</div>
		{#if undatedOpen}
			<CalendarUndated
				drafts={undated}
				{canEdit}
				{moves}
				{commands}
				{onopen}
				onclose={() => showUndated(false)}
			/>
		{/if}
	</div>
</div>

{#if peek}
	<CalendarPeek
		item={peek.item}
		anchor={peek.anchor}
		when={dates.moment(peek.item.at)}
		status={stateOf(peek.item)}
		channelNames={namesOf(peek.item)}
	/>
{/if}

<CalendarDayDrawer
	bind:open={drawerOpen}
	title={drawerDay && labels.long(drawerDay)}
	items={posts(drawerDay)}
	newHref={drawerDay ? newOnDay(drawerDay) : ''}
	{onnew}
>
	{#snippet card(item)}
		{@render dayCard(item, () => {
			drawerOpen = false;
			onopen(item.publication);
		})}
	{/snippet}
</CalendarDayDrawer>
