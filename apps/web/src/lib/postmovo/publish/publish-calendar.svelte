<script lang="ts">
	// PostMovo fork: the Publish calendar, as the product film shows it: every
	// post is its cover, the networks it goes to and its time, never its title.
	// A week or day has hour rows with one card per post; a month has a small
	// card per post, with "+N more" opening the day in a drawer. A post that
	// goes to several channels at once is one entry, all in the workspace time
	// zone. Resting the mouse on a post shows it larger, a click opens its
	// details, an empty future day or hour opens the composer there, and a
	// queued post drags to another day and quarter hour. Drafts without a day
	// wait in the "No date" list beside the grid and drag onto it; a dated
	// draft drags back to lose its day.
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { schedulingPublicationsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { CircleDashed } from '@lucide/svelte';
	import { CalendarDate } from '@internationalized/date';
	import type { SocialAccount } from '#lib/api/client.ts';
	import {
		parseScheduleDateParam,
		workspaceScheduleMoveToDate
	} from '#lib/components/compose/schedule-timezone.ts';
	import { defaultDraftTime, draftScheduleAt } from '#lib/calendar/draft-plan.ts';
	import { planDraft } from '#lib/calendar/plan-draft.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { schedulingQueryAPI } from '#lib/query/scheduling.ts';
	import { showToast } from '#lib/toast.ts';
	import Segmented from '../segmented.svelte';
	import { refreshPublishViews, rescheduleVariant, unplanDraft } from './api.ts';
	import type { ChannelSelection } from './channel-filter.ts';
	import type { Tag } from '../tags/tags.ts';
	import CalendarCard from './calendar-card.svelte';
	import CalendarDayDrawer from './calendar-day-drawer.svelte';
	import CalendarPeek from './calendar-peek.svelte';
	import CalendarUndated from './calendar-undated.svelte';
	import {
		addDays,
		calendarDays,
		calendarEntries,
		calendarGroupGone,
		calendarGroups,
		calendarGroupText,
		hourInZone,
		monthWeeks,
		quarterFromOffset,
		shiftAnchor,
		zonedDayStart,
		zonedInstant,
		type CalendarFilter,
		type CalendarGroup,
		type CalendarMode,
		type CalendarPost
	} from './calendar.ts';
	import { offNetworkStatus } from './network-deletion.ts';
	import PostCover from './post-cover.svelte';
	import { postCover } from './post-cover.ts';
	import {
		dayInZone,
		newPostHref,
		postText,
		timeInZone,
		type Publication,
		type Rendition
	} from './queue.ts';

	let {
		workspaceId,
		timeZone,
		workspaceZone,
		weekStartsOn,
		channel,
		channels,
		matches,
		tagsOf,
		canEdit,
		accountByID,
		channelName,
		formatTime,
		onNewPost,
		onOpenPost,
		dayCard,
		undated,
		draftHref,
		onPlanDraft,
		undatedFooter,
		toolbarEnd
	}: {
		workspaceId: string;
		/** The zone the calendar shows. */
		timeZone: string;
		/** The zone the composer plans in. */
		workspaceZone: string;
		weekStartsOn: number;
		channel: string;
		channels: ChannelSelection;
		matches: (publication: Publication) => boolean;
		tagsOf: (publication: Publication) => Tag[];
		canEdit: boolean;
		accountByID: Map<string, SocialAccount>;
		channelName: (account: SocialAccount | undefined, platform?: string) => string;
		formatTime: (at: string) => string;
		onNewPost: (event: MouseEvent) => void;
		/** Opens a post's details. */
		onOpenPost: (item: CalendarPost) => void;
		/** One post in the day drawer; its second argument opens the post's details. */
		dayCard: Snippet<[CalendarGroup, () => void]>;
		/** Drafts with no day yet, already narrowed by the page's filters. */
		undated: Publication[];
		draftHref: (publication: Publication) => string;
		onPlanDraft: (publication: Publication) => void;
		undatedFooter?: Snippet;
		toolbarEnd?: Snippet;
	} = $props();

	// How many posts a month's day and a week's hour show before "+N more".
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
	// Phones show one day of the week at a time, picked from a strip of days.
	const narrow = new MediaQuery('(max-width: 639px)');
	// The calendar opens in the view last picked in this browser: at first the
	// week, or the month on a phone, where a week is one day at a time.
	const rangeKey = 'postmovo.calendar.range';
	const ranges = ['day', 'week', 'month'] as const;
	const knownRange = (value: string | null) => ranges.find((range) => range === value);
	const mode = $derived<CalendarMode>(
		knownRange(page.url.searchParams.get('range')) ??
			knownRange(readLocalStorage(rangeKey)) ??
			(narrow.current ? 'month' : 'week')
	);
	const status = $derived<CalendarFilter>(
		(['queued', 'draft', 'published', 'failed'] as const).find(
			(value) => value === page.url.searchParams.get('posts')
		) ?? 'all'
	);
	const anchor = $derived(
		parseScheduleDateParam(page.url.searchParams.get('date'))?.toString() ?? today
	);
	const allDays = $derived(calendarDays(anchor, mode, weekStartsOn));
	const days = $derived(mode === 'month' ? monthWeeks(allDays, anchor) : allDays);
	const strip = $derived(calendarDays(anchor, 'week', weekStartsOn));
	const single = $derived(narrow.current || mode === 'day');
	const columns = $derived(single ? [anchor] : days);
	const gridColumns = $derived(
		single
			? 'grid-cols-[3.25rem_minmax(0,1fr)] sm:grid-cols-[3.5rem_minmax(0,1fr)]'
			: 'grid-cols-[3.5rem_repeat(7,minmax(0,1fr))]'
	);
	// A phone's strip marks the days that have posts, so it reads its whole week.
	const loaded = $derived(narrow.current && mode === 'day' ? strip : days);
	const rangeFrom = $derived(zonedDayStart(loaded[0], timeZone).toISOString());
	const rangeBefore = $derived(
		zonedDayStart(addDays(loaded.at(-1) ?? anchor, 1), timeZone).toISOString()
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
			channels,
			status,
			matches: (publication) => matches(publication)
		})
	);
	// One entry per post and moment, with every channel it reaches then.
	const grouped = $derived(
		new Map(
			[...entries].map(([day, list]) => [
				day,
				calendarGroups(list.filter((entry): entry is CalendarPost => entry.kind === 'post'))
			])
		)
	);
	const posts = (day: string) => grouped.get(day) ?? [];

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
		setParams({ date: date === today ? '' : date, range });
	}
	function chooseRange(range: CalendarMode) {
		writeLocalStorage(rangeKey, range);
		setView({ range });
	}

	const dayNumber = (day: string) => Number(day.slice(8));
	function weekday(day: string, style: 'narrow' | 'short' | 'long' = 'short') {
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
			weekday: style,
			timeZone: 'UTC'
		});
	}
	// "Dec 1" on a month's first day, else the day's number.
	function dayLabel(day: string) {
		if (dayNumber(day) !== 1) return String(dayNumber(day));
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
	const rangeLabel = $derived(
		mode === 'day'
			? new Date(`${anchor}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
					weekday: narrow.current ? 'short' : 'long',
					month: narrow.current ? 'short' : 'long',
					day: 'numeric',
					year: 'numeric',
					timeZone: 'UTC'
				})
			: mode === 'week'
				? new Intl.DateTimeFormat(getLocaleTag(), {
						month: 'short',
						day: 'numeric',
						year: 'numeric',
						timeZone: 'UTC'
					}).formatRange(
						new Date(`${days[0]}T12:00:00Z`),
						new Date(`${days.at(-1) ?? anchor}T12:00:00Z`)
					)
				: new Date(`${anchor.slice(0, 8)}15T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
						month: 'long',
						year: 'numeric',
						timeZone: 'UTC'
					})
	);
	const rangeOptions = $derived([
		{ value: 'month', label: m.calendar_month_view() },
		{ value: 'week', label: m.calendar_week_view() },
		{ value: 'day', label: m.analytics_export_group_day() }
	] satisfies { value: CalendarMode; label: string }[]);
	const stepLabels = {
		day: [m.postmovo_calendar_previous_day, m.postmovo_calendar_next_day],
		week: [m.calendar_previous_week, m.calendar_next_week],
		month: [m.calendar_previous, m.calendar_next]
	} satisfies Record<CalendarMode, [() => string, () => string]>;
	function hourLabel(hour: number) {
		return new Date(Date.UTC(2026, 0, 1, hour)).toLocaleTimeString(timeLocale(), {
			hour: 'numeric',
			timeZone: 'UTC'
		});
	}
	function slotLabel(at: Date) {
		return at.toLocaleString(timeLocale(), {
			weekday: 'short',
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
		// A day without an hour starts at nine, not at the composer's own default.
		let minutes = (hour ?? 9) * 60;
		if (day === today && (hour === null || hour === nowHour))
			minutes = Math.min(23 * 60 + 45, nowHour * 60 + Math.ceil((nowMinute + 1) / 15) * 15);
		const at = zonedInstant(day, minutes, timeZone).toISOString();
		return resolveAppPath(newPostHref({ at, accountId: channel }, workspaceZone));
	}

	// The week opens on the current hour when posts are near it, else on the
	// first post it has.
	const hoursInView = 8;
	let scroller = $state<HTMLElement>();
	let scrolledFor = '';
	$effect(() => {
		if (mode === 'month') scrolledFor = '';
		if (mode === 'month' || !scroller || publicationsQuery.isPending) return;
		const key = `${mode}:${days[0]}:${single ? anchor : ''}`;
		if (scrolledFor === key) return;
		scrolledFor = key;
		const taken = columns
			.flatMap((day) => posts(day))
			.map((item) => hourInZone(item.at, timeZone))
			.sort((left, right) => left - right);
		let hour = columns.includes(today) ? Math.max(0, nowHour - 1) : 8;
		const near =
			columns.includes(today) && taken.some((value) => value >= hour && value < hour + hoursInView);
		if (!near && taken.length > 0) hour = taken[0];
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
	let dragging = $state.raw<CalendarGroup>();
	// A draft from the "No date" list on its way to a day.
	let draggingDraft = $state.raw<Publication>();
	let dropCell = $state('');
	let dropQuarter = $state(0);
	let moving = $state('');
	const movable = (item: CalendarGroup) =>
		canEdit && (item.status === 'queued' || item.status === 'draft') && !moving;
	function startDrag(event: DragEvent, item: CalendarGroup) {
		hidePeek();
		dragging = item;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', item.key);
		}
	}
	function startDraftDrag(event: DragEvent, draft: Publication) {
		draggingDraft = draft;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', draft.id);
		}
	}
	function endDrag() {
		dragging = undefined;
		draggingDraft = undefined;
		dropCell = '';
	}
	function hourTarget(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		const rect = cell.getBoundingClientRect();
		const quarter = quarterFromOffset(event.clientY - rect.top, rect.height);
		const at = zonedInstant(day, hour * 60 + quarter * 15, timeZone);
		// Nothing drops in the past, or in the hour a clock change skips.
		const open = at.getTime() > Date.now() && hourInZone(at.toISOString(), timeZone) === hour;
		return { quarter, at, open };
	}
	function overHour(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		if (!dragging && !draggingDraft) return;
		const { quarter, open } = hourTarget(event, cell, day, hour);
		if (!open) {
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
		const draft = draggingDraft;
		if (!item && !draft) return;
		const { at, open } = hourTarget(event, cell, day, hour);
		endDrag();
		if (!open) return;
		event.preventDefault();
		if (item) void move(item, at.toISOString());
		else if (draft) void plan(draft, at.toISOString());
	}
	function monthTarget(item: CalendarGroup, day: string) {
		const [year, month, date] = day.split('-').map(Number);
		return workspaceScheduleMoveToDate(item.at, new CalendarDate(year, month, date), timeZone);
	}
	// A post keeps its time of day on another day of the month; a draft with
	// no time takes 9:00, or the next quarter hour today.
	function dayTarget(day: string) {
		if (dragging) return monthTarget(dragging, day);
		if (!draggingDraft) return undefined;
		const [year, month, date] = day.split('-').map(Number);
		const planned = draftScheduleAt(
			new CalendarDate(year, month, date),
			defaultDraftTime(day, today, nowHour * 60 + nowMinute),
			timeZone
		);
		return 'scheduledAt' in planned ? planned.scheduledAt : undefined;
	}
	function overDay(event: DragEvent, day: string) {
		const at = dayTarget(day);
		if (!at || Date.parse(at) <= Date.now()) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		dropCell = day;
	}
	function dropDay(event: DragEvent, day: string) {
		const item = dragging;
		const draft = draggingDraft;
		const at = dayTarget(day);
		endDrag();
		if (!at || Date.parse(at) <= Date.now()) return;
		event.preventDefault();
		if (item) void move(item, at);
		else if (draft) void plan(draft, at);
	}
	function leaveCell(event: DragEvent, cell: HTMLElement, key: string) {
		if (event.relatedTarget instanceof Node && cell.contains(event.relatedTarget)) return;
		if (dropCell === key) dropCell = '';
	}
	// Every channel of the entry moves with it, one after the other, each from
	// the revision the one before left.
	async function move(item: CalendarGroup, at: string, undo = false) {
		if (at === item.at) return;
		moving = item.key;
		try {
			let saved = item.publication;
			for (const rendition of item.renditions) {
				saved = await rescheduleVariant(saved, rendition.id, at);
			}
			const title = calendarGroupText(item) || m.common_untitled_post();
			const date = formatMoment(at);
			showToast(
				m.calendar_rescheduled({
					title: shortTitle(title),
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

	const shortTitle = (title: string) => (title.length > 40 ? `${title.slice(0, 40)}…` : title);
	// A draft from the list takes a day and time and stays a draft.
	async function plan(draft: Publication, at: string) {
		moving = draft.id;
		try {
			const title = draft.title.trim() || postText(draft) || m.common_untitled_post();
			const saved = await planDraft(
				{
					id: draft.id,
					workspaceId: draft.workspace_id,
					revision: draft.revision,
					title,
					scheduledAt: ''
				},
				at,
				timeZone
			);
			if (!saved) return;
			refreshPublishViews(draft.workspace_id);
			const date = formatMoment(at);
			showToast(m.calendar_draft_planned({ title: shortTitle(title), date }), 'success', {
				actionLabel: m.common_undo(),
				onAction: () => void unplan(saved, true)
			});
		} catch (error) {
			showToast(toUserMessage(error, m.calendar_plan_draft_failed()), 'error');
		} finally {
			moving = '';
		}
	}
	function formatMoment(at: string) {
		return new Date(at).toLocaleString(timeLocale(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	// A dated draft dropped on the list goes back to having no day.
	async function unplan(draft: Publication, undo = false) {
		moving = draft.id;
		try {
			await unplanDraft(draft);
			if (!undo) showToast(m.postmovo_calendar_date_removed(), 'success');
		} catch (error) {
			showToast(toUserMessage(error, m.calendar_reschedule_failed()), 'error');
		} finally {
			moving = '';
		}
	}
	function dropOnUndated() {
		const item = dragging;
		endDrag();
		if (item?.status === 'draft') void unplan(item.publication);
	}

	// The list stays open or closed per browser.
	const undatedKey = 'postmovo.calendar.no-date';
	function readUndatedOpen() {
		try {
			return globalThis.localStorage?.getItem(undatedKey) === '1';
		} catch {
			return false;
		}
	}
	let undatedOpen = $state(readUndatedOpen());
	function showUndated(open: boolean) {
		undatedOpen = open;
		try {
			globalThis.localStorage?.setItem(undatedKey, open ? '1' : '0');
		} catch {
			// Private browsing can refuse storage; the choice then lasts for this page.
		}
	}

	let expanded = $state<string[]>([]);
	// The day drawer: every post of one day. It follows the loaded posts, so a
	// change made from it shows.
	let drawerDay = $state('');
	let drawerOpen = $state(false);
	function openDay(day: string) {
		drawerDay = day;
		drawerOpen = true;
	}
	function namesOf(item: CalendarGroup) {
		return item.renditions.map((rendition) =>
			channelName(accountByID.get(rendition.social_account_id), rendition.platform)
		);
	}
	const stateLabels = {
		queued: m.activity_status_scheduled,
		draft: m.activity_status_draft,
		published: m.activity_tab_published,
		failed: m.activity_tab_failed
	} satisfies Record<CalendarGroup['status'], () => string>;
	const stateLabel = (item: CalendarGroup) =>
		(calendarGroupGone(item) && offNetworkStatus(item.renditions)) || stateLabels[item.status]();

	// A larger look at the post the mouse rests on. Moving on to the next post
	// shows that one at once.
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
				if (card.isConnected && !dragging && !draggingDraft)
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

	// A phone's month shows one post of each day: the first with a picture.
	const face = (items: readonly CalendarGroup[]) =>
		items.find((item) => postCover(item.publication, item.renditions)) ?? items[0];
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

<svelte:window onscrollcapture={hidePeek} />

{#snippet card(item: CalendarGroup, look: 'cover' | 'row')}
	<CalendarCard
		{item}
		channelNames={namesOf(item)}
		time={formatTime(item.at)}
		status={stateLabel(item)}
		tags={tagsOf(item.publication)}
		{look}
		onclick={() => {
			hidePeek();
			onOpenPost(item);
		}}
		onpointerenter={(event) => showPeek(event, item)}
		onpointerleave={hidePeek}
		draggable={movable(item)}
		dragging={dragging?.key === item.key}
		busy={moving === item.key}
		ondragstart={(event) => (movable(item) ? startDrag(event, item) : event.preventDefault())}
		ondragend={endDrag}
	/>
{/snippet}

{#snippet dayHead(day: string)}
	<span
		class={[
			'inline-flex h-6 min-w-6 items-center justify-center rounded-full px-1.5 text-[13px] font-semibold tabular-nums',
			day === today && 'bg-primary text-primary-foreground'
		]}>{dayNumber(day)}</span
	>
{/snippet}

{#snippet step(label: string, direction: -1 | 1)}
	<button
		type="button"
		class="relative grid h-full w-8 place-items-center rounded-md text-muted-foreground after:absolute after:inset-x-0 after:-inset-y-1 hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:w-11"
		aria-label={label}
		title={label}
		onclick={() => setView({ date: shiftAnchor(anchor, mode, direction) })}
		><ThemeIcon role={direction < 0 ? 'chevron-left' : 'chevron-right'} class="size-4" /></button
	>
{/snippet}

<div class="flex flex-col gap-3" data-testid="publish-calendar" data-range={mode}>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<div class="flex min-w-0 items-center gap-3">
			<!-- One control for moving through time, in the frame of the view switch. -->
			<div
				class="inline-flex h-9 shrink-0 items-center rounded-lg border bg-background p-0.5 [@media(pointer:coarse)]:h-11"
			>
				{@render step(stepLabels[mode][0](), -1)}
				<button
					type="button"
					class="relative h-full rounded-md px-2 text-sm font-medium after:absolute after:inset-x-0 after:-inset-y-1 hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					onclick={() => setView({ date: today })}
					data-testid="calendar-today">{m.common_today()}</button
				>
				{@render step(stepLabels[mode][1](), 1)}
			</div>
			<h2
				class="min-w-0 truncate text-lg font-semibold tracking-tight"
				aria-live="polite"
				data-testid="calendar-title"
			>
				{rangeLabel}
			</h2>
		</div>
		<div
			class="ms-auto flex flex-wrap items-center gap-x-3 gap-y-2 max-sm:w-full max-sm:justify-between max-sm:gap-x-2"
		>
			<div class="flex items-center gap-2">
				<Button
					variant={undatedOpen ? 'secondary' : 'outline'}
					aria-pressed={undatedOpen}
					onclick={() => showUndated(!undatedOpen)}
					data-testid="calendar-undated-toggle"
					><ThemeIcon
						role="file"
						class="size-4 max-sm:hidden"
					/>{m.postmovo_calendar_no_date()}{#if undated.length}<span
							class="rounded-full bg-primary/10 px-1.5 text-xs font-semibold text-primary tabular-nums"
							>{undated.length}</span
						>{/if}</Button
				>
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button {...props} variant="outline" data-testid="calendar-status"
								><CircleDashed class="size-4" aria-hidden="true" /><span
									class={status === 'all' ? 'max-sm:sr-only' : undefined}>{statusLabel}</span
								><ThemeIcon role="chevron-down" class="size-4 max-sm:hidden" /></Button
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
			</div>
			<Segmented
				label={m.image_editor_view()}
				value={mode}
				options={rangeOptions}
				onchange={chooseRange}
				testid="calendar-range"
			/>
			{@render toolbarEnd?.()}
		</div>
	</div>

	<div class="flex flex-col gap-3 lg:flex-row-reverse lg:items-start">
		{#if undatedOpen}
			<CalendarUndated
				drafts={undated}
				{canEdit}
				accepting={dragging?.status === 'draft'}
				draggingId={draggingDraft?.id ?? ''}
				busyId={moving}
				{accountByID}
				{channelName}
				{tagsOf}
				hrefOf={draftHref}
				onPlan={onPlanDraft}
				onDragStart={startDraftDrag}
				onDragEnd={endDrag}
				onDropDated={dropOnUndated}
				onClose={() => showUndated(false)}
				footer={undatedFooter}
			/>
		{/if}
		{#if publicationsQuery.isError && !publicationsQuery.data}
			<InlineNotice tone="error" message={m.activity_failed_posts()} class="min-w-0 flex-1">
				{#snippet actions()}
					<Button
						variant="outline"
						size="sm"
						disabled={publicationsQuery.isFetching}
						onclick={() => void publicationsQuery.refetch()}>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{:else if mode !== 'month'}
			<div class="min-w-0 flex-1 overflow-hidden rounded-2xl border bg-background">
				<div
					bind:this={scroller}
					class="max-h-[calc(100dvh-16rem)] min-h-96 overflow-auto"
					data-testid="calendar-week"
				>
					<div class={single ? '' : 'min-w-[52rem]'}>
						{#if narrow.current}
							<div
								class="sticky top-0 z-20 grid grid-cols-7 gap-0.5 border-b bg-background p-1"
								data-calendar-header
							>
								{#each strip as day (day)}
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
								class={['sticky top-0 z-20 grid border-b bg-background', gridColumns]}
								data-calendar-header
							>
								<div></div>
								{#each columns as day (day)}
									<button
										type="button"
										class={[
											'flex items-center justify-center gap-0.5 border-s py-2 text-[13px] font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset',
											day === today ? 'gap-1.5 text-foreground' : 'text-muted-foreground',
											single ? 'pointer-events-none' : 'hover:bg-muted/60'
										]}
										aria-current={day === today ? 'date' : undefined}
										aria-label={`${weekday(day, 'long')} ${dayNumber(day)}`}
										disabled={single}
										onclick={() => setView({ date: day, range: 'day' })}
										data-testid="calendar-day-head"
									>
										{weekday(day)}
										<span class={day === today ? '' : 'text-foreground'}
											>{@render dayHead(day)}</span
										>
									</button>
								{/each}
							</div>
						{/if}
						{#each hours as hour (hour)}
							<div class={['grid border-b last:border-b-0', gridColumns]} data-hour={hour}>
								<div
									class="relative px-2 pt-1.5 text-end text-[11px] text-muted-foreground tabular-nums"
								>
									{#if hour === nowHour && columns.includes(today)}
										<span class={nowMinute < 24 ? 'invisible' : undefined}>{hourLabel(hour)}</span>
										<span
											class="absolute end-1 -translate-y-1/2 rounded-md bg-primary px-1 text-[10px] leading-4 font-semibold whitespace-nowrap text-primary-foreground"
											style:top={`${(nowMinute / 60) * 100}%`}
											aria-hidden="true">{formatTime(new Date(now).toISOString())}</span
										>
									{:else}
										{hourLabel(hour)}
									{/if}
								</div>
								{#each columns as day (day)}
									{@const key = `${day}:${hour}`}
									{@const items = posts(day).filter(
										(item) => hourInZone(item.at, timeZone) === hour
									)}
									{@const open = single || expanded.includes(key) || items.length <= hourCellLimit}
									{@const shown = open ? items : items.slice(0, hourCellLimit - 1)}
									{@const past = isPast(day, hour)}
									<div
										class={[
											'group @container relative flex min-h-14 min-w-0 gap-1.5 border-s p-1',
											single && !narrow.current ? 'flex-wrap content-start' : 'flex-col',
											past ? 'bg-muted/40' : day === today && !single && 'bg-primary/4'
										]}
										ondragover={(event) => overHour(event, event.currentTarget, day, hour)}
										ondragleave={(event) => leaveCell(event, event.currentTarget, key)}
										ondrop={(event) => dropHour(event, event.currentTarget, day, hour)}
										role="group"
										aria-label={`${weekday(day, 'long')} ${dayNumber(day)}, ${hourLabel(hour)}`}
										data-testid="calendar-hour"
									>
										<!-- An empty future hour is one target for a new post; an hour
											 with posts offers a corner "+". Both show on hover only. -->
										{#if canEdit && !past && !dragging && !draggingDraft}
											{@const empty = items.length === 0}
											<a
												href={newPostHrefAt(day, hour)}
												onclick={onNewPost}
												tabindex="-1"
												class={[
													'absolute z-[7] flex items-center justify-center gap-1 rounded-md text-xs font-medium text-primary opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100',
													empty
														? 'inset-0.5 bg-primary/5'
														: 'end-1 bottom-1 size-5 border bg-background hover:bg-primary/5'
												]}
												aria-label={m.postmovo_calendar_new_at({
													time: slotLabel(zonedInstant(day, hour * 60, timeZone))
												})}
												data-testid="calendar-new-at"
											>
												<ThemeIcon role="add" class="size-3.5" />{#if empty}{hourLabel(hour)}{/if}
											</a>
										{/if}
										<!-- The slot the post drops into, with the quarter hour it takes. -->
										{#if dropCell === key}
											<div
												class="pointer-events-none absolute inset-0.5 z-10 rounded-xl border-2 border-dashed border-primary bg-primary/12"
											>
												<span
													class="absolute inset-x-1.5 border-t-2 border-primary"
													style:top={`${dropQuarter * 25}%`}
													hidden={dropQuarter === 0}
												></span>
												<span
													class="absolute start-1 z-30 rounded-md bg-primary px-1.5 py-0.5 text-[11px] font-semibold whitespace-nowrap text-primary-foreground tabular-nums"
													style:top={`calc(${dropQuarter * 25}% + 3px)`}
													>{formatTime(
														zonedInstant(day, hour * 60 + dropQuarter * 15, timeZone).toISOString()
													)}</span
												>
											</div>
										{/if}
										{#each shown as item (item.key)}
											<div class={['relative z-[5] min-w-0', single && !narrow.current && 'w-44']}>
												{@render card(
													item,
													narrow.current || (!single && items.length > 1) ? 'row' : 'cover'
												)}
											</div>
										{/each}
										{#if !open}
											<button
												type="button"
												class="relative z-[5] self-start rounded-md px-1.5 py-0.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
												onclick={() => (expanded = [...expanded, key])}
												>{m.scratchpad_more_day({ count: items.length - shown.length })}</button
											>
										{/if}
										{#if day === today && hour === nowHour}
											<div
												class="pointer-events-none absolute inset-x-0 z-[6] border-t-2 border-primary before:absolute before:-start-1 before:-top-[5px] before:size-2 before:rounded-full before:bg-primary"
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
			<div
				class="min-w-0 flex-1 overflow-hidden rounded-2xl border bg-background"
				data-testid="calendar-month"
			>
				<div class="grid grid-cols-7 border-b" aria-hidden="true">
					{#each days.slice(0, 7) as day (day)}
						<div
							class="px-2.5 py-2 text-xs font-medium text-muted-foreground max-sm:px-0 max-sm:text-center"
						>
							{weekday(day, narrow.current ? 'narrow' : 'short')}
						</div>
					{/each}
				</div>
				<!-- The weeks share the height the window leaves, and grow past it only
					 with the posts of a full day. -->
				<ol
					class="grid grid-cols-7"
					style:grid-auto-rows={narrow.current
						? undefined
						: `minmax(calc((100dvh - 17rem) / ${days.length / 7}), auto)`}
				>
					{#each days as day (day)}
						{@const items = posts(day)}
						{@const past = day < today}
						{#if narrow.current}
							<!-- A phone's month shows one cover for each day; a tap opens the day. -->
							<li
								class="border-e border-b [&:nth-child(7n)]:border-e-0 [&:nth-last-child(-n+7)]:border-b-0"
								data-testid="calendar-day"
							>
								<button
									type="button"
									class={[
										'flex h-full min-h-18 w-full flex-col items-center gap-1 px-1 pt-1 pb-1.5 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset',
										inMonth(day) ? 'text-foreground' : 'bg-muted/40 text-muted-foreground'
									]}
									aria-current={day === today ? 'date' : undefined}
									aria-label={`${weekday(day, 'long')} ${dayNumber(day)}, ${
										items.length === 1
											? m.activity_thread_post_one({ count: 1 })
											: m.calendar_day_posts_summary({ count: items.length })
									}`}
									onclick={() => openDay(day)}
								>
									{@render dayHead(day)}
									{#if items.length}
										{@const first = face(items)}
										<span class="relative block w-full max-w-11" aria-hidden="true">
											<PostCover
												publication={first.publication}
												words={calendarGroupText(first)}
												renditions={first.renditions}
												faded={first.status === 'draft'}
												size="tiny"
												class={[
													'aspect-square w-full rounded-lg',
													items.some((item) => item.status === 'failed') &&
														'ring-2 ring-destructive'
												]
													.filter(Boolean)
													.join(' ')}
											/>
											{#if items.length > 1}
												<span
													class="absolute -end-1 -bottom-1 grid h-4 min-w-4 place-items-center rounded-full bg-foreground px-1 text-[10px] font-semibold text-background tabular-nums ring-2 ring-background"
													>{items.length}</span
												>
											{/if}
										</span>
									{/if}
								</button>
							</li>
						{:else}
							<li
								class={[
									'group @container relative flex min-h-32 min-w-0 flex-col gap-1 border-e border-b p-1 [&:nth-child(7n)]:border-e-0 [&:nth-last-child(-n+7)]:border-b-0',
									!inMonth(day) && 'bg-muted/40'
								]}
								ondragover={(event) => overDay(event, day)}
								ondragleave={(event) => leaveCell(event, event.currentTarget, day)}
								ondrop={(event) => dropDay(event, day)}
								data-testid="calendar-day"
							>
								{#if dropCell === day}
									<div
										class="pointer-events-none absolute inset-0.5 z-10 rounded-xl border-2 border-dashed border-primary bg-primary/12"
									></div>
								{/if}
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
										aria-label={`${weekday(day, 'long')} ${dayNumber(day)}`}
										onclick={() => setView({ date: day, range: 'day' })}
										data-testid="calendar-day-open">{dayLabel(day)}</button
									>
									{#if canEdit && !past}
										<a
											href={newPostHrefAt(day, null)}
											onclick={onNewPost}
											class="flex size-6 items-center justify-center rounded-md text-primary opacity-0 transition-opacity group-hover:opacity-100 hover:bg-primary/10 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
									{@render card(item, 'row')}
								{/each}
								{#if items.length > monthCellLimit}
									<button
										type="button"
										class="self-start rounded-md px-1.5 py-0.5 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
										onclick={() => openDay(day)}
										data-testid="calendar-more"
										>{m.scratchpad_more_day({ count: items.length - monthCellLimit })}</button
									>
								{/if}
							</li>
						{/if}
					{/each}
				</ol>
			</div>
		{/if}
	</div>
</div>

{#if peek}
	<CalendarPeek
		item={peek.item}
		anchor={peek.anchor}
		when={formatMoment(peek.item.at)}
		status={stateLabel(peek.item)}
		channelNames={namesOf(peek.item)}
	/>
{/if}

<CalendarDayDrawer
	bind:open={drawerOpen}
	day={drawerDay}
	items={posts(drawerDay)}
	{timeZone}
	{hourLabel}
	newHref={canEdit && drawerDay >= today ? newPostHrefAt(drawerDay, null) : ''}
	{onNewPost}
>
	{#snippet card(item)}
		{@render dayCard(item, () => {
			drawerOpen = false;
			onOpenPost(item);
		})}
	{/snippet}
</CalendarDayDrawer>
