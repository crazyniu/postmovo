<script lang="ts">
	// PostMovo fork: the Publish calendar, laid out as Zernio's. A month of
	// plain lines (time, networks, text) with "+N more" opening the day in a
	// drawer, or a week or day of hour rows with one card per post, all in the
	// workspace time zone. A post that goes to several channels at once is one
	// entry. A click opens the post's details, an empty future day or hour
	// opens the composer there, and a queued post drags to another day and
	// quarter hour. Drafts without a day wait in the "No date" list beside the
	// grid and drag onto it; a dated draft drags back to lose its day.
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { schedulingPublicationsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { CalendarDate } from '@internationalized/date';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { workspaceScheduleMoveToDate } from '#lib/components/compose/schedule-timezone.ts';
	import { defaultDraftTime, draftScheduleAt } from '#lib/calendar/draft-plan.ts';
	import { planDraft } from '#lib/calendar/plan-draft.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { schedulingQueryAPI } from '#lib/query/scheduling.ts';
	import { showToast } from '#lib/toast.ts';
	import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';
	import Segmented from '../segmented.svelte';
	import { refreshPublishViews, rescheduleVariant, unplanDraft } from './api.ts';
	import type { ChannelSelection } from './channel-filter.ts';
	import type { Tag } from '../tags/tags.ts';
	import CalendarCard from './calendar-card.svelte';
	import CalendarDayDrawer from './calendar-day-drawer.svelte';
	import CalendarUndated from './calendar-undated.svelte';
	import {
		addDays,
		calendarDays,
		calendarEntries,
		calendarGroups,
		hourInZone,
		monthWeeks,
		quarterFromOffset,
		renditionTitle,
		shiftAnchor,
		zonedDayStart,
		zonedInstant,
		type CalendarFilter,
		type CalendarGroup,
		type CalendarMode,
		type CalendarPost
	} from './calendar.ts';
	import { dayInZone, postText, timeInZone, type Publication, type Rendition } from './queue.ts';

	let {
		workspaceId,
		timeZone,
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
		timeZone: string;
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

	// A month's day shows four lines before "+N more", as Zernio's.
	const monthCellLimit = 4;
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
	// The month is the view the calendar opens in.
	const mode = $derived<CalendarMode>(
		(['day', 'week'] as const).find((value) => value === page.url.searchParams.get('range')) ??
			'month'
	);
	const status = $derived<CalendarFilter>(
		(['queued', 'draft', 'published', 'failed'] as const).find(
			(value) => value === page.url.searchParams.get('posts')
		) ?? 'all'
	);
	const requestedDay = $derived(page.url.searchParams.get('date') ?? '');
	const anchor = $derived(/^\d{4}-\d{2}-\d{2}$/.test(requestedDay) ? requestedDay : today);
	// The first day of the week is the workspace's until someone picks another
	// here; the pick stays in this browser.
	const weekStartKey = $derived(`postmovo.calendar.week-start.${workspaceId}`);
	let weekStartPick = $state.raw<{ key: string; day: number }>();
	const weekStart = $derived.by(() => {
		if (weekStartPick?.key === weekStartKey) return weekStartPick.day;
		const stored = readLocalStorage(weekStartKey);
		return stored === '0' || stored === '1' ? Number(stored) : weekStartsOn;
	});
	function pickWeekStart(day: number) {
		weekStartPick = { key: weekStartKey, day };
		writeLocalStorage(weekStartKey, String(day));
	}
	const allDays = $derived(calendarDays(anchor, mode, weekStart));
	const days = $derived(mode === 'month' ? monthWeeks(allDays, anchor) : allDays);
	// Phones show one day of the week at a time, picked from a strip of days.
	const narrow = new MediaQuery('(max-width: 639px)');
	const strip = $derived(calendarDays(anchor, 'week', weekStart));
	const single = $derived(narrow.current || mode === 'day');
	const columns = $derived(single ? [anchor] : days);
	const gridColumns = $derived(
		single
			? 'grid-cols-[3.25rem_minmax(0,1fr)] sm:grid-cols-[3.5rem_minmax(0,1fr)]'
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
		setParams({ date: date === today ? '' : date, range: range === 'month' ? '' : range });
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
					weekday: 'long',
					month: 'long',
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
	const weekStartOptions = $derived(
		// The workspace's own first day stays on offer when it is neither.
		[...new Set([0, 1, weekStart])].map((day) => ({
			value: day,
			// 2026-02-01 is a Sunday.
			label: weekday(`2026-02-0${day + 1}`)
		}))
	);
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
		let time = hour === null ? '09:00' : `${String(hour).padStart(2, '0')}:00`;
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
		if (mode === 'month' || !scroller || publicationsQuery.isPending) return;
		const key = `${mode}:${days[0]}:${single ? anchor : ''}`;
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
	let dragging = $state.raw<CalendarGroup>();
	// A draft from the "No date" list on its way to a day.
	let draggingDraft = $state.raw<Publication>();
	let dropCell = $state('');
	let dropQuarter = $state(0);
	let moving = $state('');
	const movable = (item: CalendarGroup) =>
		canEdit && (item.status === 'queued' || item.status === 'draft') && !moving;
	function startDrag(event: DragEvent, item: CalendarGroup) {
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
		return { quarter, at: zonedInstant(day, hour * 60 + quarter * 15, timeZone) };
	}
	function overHour(event: DragEvent, cell: HTMLElement, day: string, hour: number) {
		if (!dragging && !draggingDraft) return;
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
		const draft = draggingDraft;
		if (!item && !draft) return;
		const { at } = hourTarget(event, cell, day, hour);
		endDrag();
		if (at.getTime() <= Date.now()) return;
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
			const single = item.renditions.length === 1 ? item.rendition : undefined;
			const title =
				(single && renditionTitle(single)) ||
				postText(item.publication, single) ||
				m.common_untitled_post();
			const date = new Date(at).toLocaleString(timeLocale(), {
				dateStyle: 'medium',
				timeStyle: 'short',
				timeZone
			});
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
			const date = new Date(at).toLocaleString(timeLocale(), {
				dateStyle: 'medium',
				timeStyle: 'short',
				timeZone
			});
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
	// A dot per post on a phone's month, in the colour of its state.
	const dotTone = {
		queued: 'bg-primary',
		draft: 'bg-muted-foreground/50',
		published: 'bg-success-foreground',
		failed: 'bg-destructive'
	} satisfies Record<CalendarGroup['status'], string>;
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

{#snippet card(item: CalendarGroup, line: boolean)}
	<CalendarCard
		{item}
		channelNames={namesOf(item)}
		time={formatTime(item.at)}
		tags={tagsOf(item.publication)}
		{line}
		onclick={() => onOpenPost(item)}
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
			'inline-flex h-6 min-w-6 items-center justify-center rounded-md px-1.5 text-xs font-semibold tabular-nums',
			day === today && 'bg-primary text-primary-foreground'
		]}>{dayNumber(day)}</span
	>
{/snippet}

<div class="flex flex-col gap-3" data-testid="publish-calendar" data-range={mode}>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<div class="flex items-center gap-1">
			<Button
				variant="outline"
				size="sm"
				class="[@media(pointer:coarse)]:h-10"
				onclick={() => setView({ date: today })}
				data-testid="calendar-today">{m.common_today()}</Button
			>
			<Button
				variant="ghost"
				size="icon-sm"
				class="[@media(pointer:coarse)]:size-10"
				aria-label={stepLabels[mode][0]()}
				onclick={() => setView({ date: shiftAnchor(anchor, mode, -1) })}
				><ThemeIcon role="chevron-left" class="size-4" /></Button
			>
			<Button
				variant="ghost"
				size="icon-sm"
				class="[@media(pointer:coarse)]:size-10"
				aria-label={stepLabels[mode][1]()}
				onclick={() => setView({ date: shiftAnchor(anchor, mode, 1) })}
				><ThemeIcon role="chevron-right" class="size-4" /></Button
			>
			<h2 class="ms-1 text-base font-semibold" aria-live="polite" data-testid="calendar-title">
				{rangeLabel}
			</h2>
		</div>
		<div
			class="ms-auto flex flex-wrap items-center gap-x-3 gap-y-2 max-sm:w-full max-sm:justify-between max-sm:gap-x-2"
		>
			<div class="flex items-center gap-1">
				<Button
					variant={undatedOpen ? 'secondary' : 'ghost'}
					size="sm"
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
							<Button {...props} variant="ghost" size="sm" data-testid="calendar-status"
								><ThemeIcon role="filter" class="size-4" /><span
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
				onchange={(range) => setView({ range })}
				testid="calendar-range"
			/>
			<div class="max-sm:hidden">
				<Segmented
					label={m.postmovo_calendar_week_starts()}
					value={weekStart}
					options={weekStartOptions}
					onchange={pickWeekStart}
					testid="calendar-week-start"
				/>
			</div>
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
		{#if mode !== 'month'}
			<div class="min-w-0 flex-1 overflow-hidden rounded-xl border">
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
									<div
										class={[
											'flex items-center gap-1.5 border-s px-2 py-2 text-xs',
											day === today ? 'font-medium text-foreground' : 'text-muted-foreground'
										]}
										aria-current={day === today ? 'date' : undefined}
									>
										{weekday(day)}
										<span class={day === today ? '' : 'text-foreground'}
											>{@render dayHead(day)}</span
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
									{@const items = posts(day).filter(
										(item) => hourInZone(item.at, timeZone) === hour
									)}
									{@const open = expanded.includes(key) || items.length <= hourCellLimit}
									{@const shown = open ? items : items.slice(0, hourCellLimit - 1)}
									{@const past = isPast(day, hour)}
									<div
										class={[
											'group relative flex min-h-14 min-w-0 flex-col gap-1 border-s p-1',
											past ? 'bg-muted/30' : 'bg-background',
											dropCell === key && 'bg-primary/5 ring-2 ring-primary ring-inset'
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
												>{slotLabel(
													zonedInstant(day, hour * 60 + dropQuarter * 15, timeZone)
												)}</span
											>
										{/if}
										{#each shown as item (item.key)}
											<div class="relative z-[5] min-w-0">{@render card(item, false)}</div>
										{/each}
										{#if !open}
											<button
												type="button"
												class="relative z-[5] self-start rounded px-1 text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
			<div class="min-w-0 flex-1 overflow-hidden rounded-xl border" data-testid="calendar-month">
				<div class="grid grid-cols-7 border-b" aria-hidden="true">
					{#each days.slice(0, 7) as day (day)}
						<div class="px-2 py-1.5 text-xs text-muted-foreground max-sm:text-center">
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
							<!-- A phone's month is a date picker: dots for the day's posts, and
								 a tap opens the day. -->
							<li
								class="border-e border-b [&:nth-child(7n)]:border-e-0 [&:nth-last-child(-n+7)]:border-b-0"
								data-testid="calendar-day"
							>
								<button
									type="button"
									class={[
										'flex min-h-14 w-full flex-col items-center gap-1 py-1.5 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset',
										inMonth(day) ? 'text-foreground' : 'bg-muted/30 text-muted-foreground'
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
									<span class="flex h-1.5 items-center gap-0.5" aria-hidden="true">
										{#each items.slice(0, 3) as item (item.key)}
											<i class={['size-1.5 rounded-full', dotTone[item.status]]}></i>
										{/each}
									</span>
									{#if items.length > 3}
										<span class="text-[10px] leading-none text-muted-foreground" aria-hidden="true"
											>+{items.length - 3}</span
										>
									{/if}
								</button>
							</li>
						{:else}
							<li
								class={[
									'group relative flex min-h-36 min-w-0 flex-col gap-0.5 border-e border-b p-1 [&:nth-child(7n)]:border-e-0 [&:nth-last-child(-n+7)]:border-b-0',
									!inMonth(day) && 'bg-muted/30',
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
											'flex h-6 min-w-6 items-center justify-center rounded-md px-1.5 text-xs font-semibold tabular-nums focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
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
									{@render card(item, true)}
								{/each}
								{#if items.length > monthCellLimit}
									<button
										type="button"
										class="self-start rounded px-1 py-0.5 text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
