<script lang="ts">
	// PostMovo fork: Buffer's Publish calendar. A week or month in the workspace
	// time zone with each channel's queued, published and failed posts, and the
	// week's free posting slots as dashed times that open the composer. Queued
	// posts drag to another day (same time) or onto a free slot of their channel.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { schedulingPublicationsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { CalendarDate } from '@internationalized/date';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { workspaceScheduleMoveToDate } from '#lib/components/compose/schedule-timezone.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { schedulingQueryAPI } from '#lib/query/scheduling.ts';
	import { showToast } from '#lib/toast.ts';
	import { channelFreeSlotsQueryOptions, rescheduleVariant } from './api.ts';
	import {
		addDays,
		calendarDays,
		calendarEntries,
		shiftAnchor,
		zonedDayStart,
		type CalendarEntry,
		type CalendarMode,
		type CalendarPost,
		type CalendarStatus
	} from './calendar.ts';
	import { dayInZone, newPostHref, postText, type Publication, type Rendition } from './queue.ts';

	let {
		workspaceId,
		timeZone,
		weekStartsOn,
		channel,
		canEdit,
		accountByID,
		channelName,
		formatTime,
		onNewPost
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
	} = $props();

	const monthCellLimit = 3;
	const hourMs = 3_600_000;

	let now = $state(Date.now());
	$effect(() => {
		const clock = setInterval(() => (now = Date.now()), 60_000);
		return () => clearInterval(clock);
	});
	const today = $derived(dayInZone(new Date(now), timeZone));
	const mode = $derived<CalendarMode>(
		page.url.searchParams.get('range') === 'month' ? 'month' : 'week'
	);
	const requestedDay = $derived(page.url.searchParams.get('date') ?? '');
	const anchor = $derived(/^\d{4}-\d{2}-\d{2}$/.test(requestedDay) ? requestedDay : today);
	const days = $derived(calendarDays(anchor, mode, weekStartsOn));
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
	// Free slots only from now on; whole hours keep the query key steady.
	const slotsFrom = $derived(
		new Date(Math.max(Date.parse(rangeFrom), Math.floor(now / hourMs) * hourMs)).toISOString()
	);
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(workspaceId, slotsFrom, rangeBefore),
		enabled: Boolean(workspaceId) && canEdit && mode === 'week' && slotsFrom < rangeBefore
	}));
	const entries = $derived(
		calendarEntries<Rendition, Publication>({
			publications: publicationsQuery.data ?? [],
			slots: mode === 'week' && canEdit ? (slotsQuery.data ?? []) : [],
			timeZone,
			channel
		})
	);

	function setView(next: { date?: string; range?: CalendarMode }) {
		const url = new URL(page.url.href);
		const date = next.date ?? anchor;
		if (date === today) url.searchParams.delete('date');
		else url.searchParams.set('date', date);
		const range = next.range ?? mode;
		if (range === 'week') url.searchParams.delete('range');
		else url.searchParams.set('range', range);
		void goto(url, { replace: true, reset: false });
	}

	const dayNumber = (day: string) => Number(day.slice(8));
	function weekday(day: string) {
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
			weekday: 'short',
			timeZone: 'UTC'
		});
	}
	const rangeLabel = $derived.by(() => {
		if (mode === 'month') {
			return new Date(`${anchor.slice(0, 8)}15T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
				month: 'long',
				year: 'numeric',
				timeZone: 'UTC'
			});
		}
		const format = new Intl.DateTimeFormat(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			year: 'numeric',
			timeZone: 'UTC'
		});
		return format.formatRange(
			new Date(`${days[0]}T12:00:00Z`),
			new Date(`${days.at(-1)}T12:00:00Z`)
		);
	});

	const statusClass = {
		queued: 'border-s-primary bg-primary/8',
		published: 'border-s-success-foreground bg-success/15',
		failed: 'border-s-destructive bg-destructive/10'
	} satisfies Record<CalendarStatus, string>;
	const statusSwatch = {
		queued: 'bg-primary',
		published: 'bg-success-foreground',
		failed: 'bg-destructive'
	} satisfies Record<CalendarStatus, string>;
	const statusLabel = {
		queued: m.postmovo_publish_queue,
		published: m.activity_tab_published,
		failed: m.activity_tab_failed
	} satisfies Record<CalendarStatus, () => string>;
	const weekdays = $derived(days.slice(0, 7));

	// Drag to reschedule. Only queued posts move, and only by someone who can edit.
	let dragging = $state.raw<CalendarPost>();
	let dropTarget = $state('');
	let moving = $state('');
	const movable = (item: CalendarEntry) =>
		canEdit && item.kind === 'post' && item.status === 'queued';
	function startDrag(event: DragEvent, item: CalendarPost) {
		dragging = item;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', item.key);
		}
	}
	function endDrag() {
		dragging = undefined;
		dropTarget = '';
	}
	// A slot accepts only a post of its own channel; a day accepts any.
	function accepts(target: { day: string } | CalendarEntry) {
		if (!dragging || moving) return false;
		if ('kind' in target) {
			return target.kind === 'slot' && target.accountId === dragging.rendition.social_account_id;
		}
		return true;
	}
	function over(event: DragEvent, key: string, target: { day: string } | CalendarEntry) {
		if (!accepts(target)) return;
		event.preventDefault();
		event.stopPropagation();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		dropTarget = key;
	}
	function leave(key: string) {
		if (dropTarget === key) dropTarget = '';
	}
	function drop(event: DragEvent, target: { day: string } | CalendarEntry) {
		const item = dragging;
		const accepted = accepts(target);
		endDrag();
		if (!item || !accepted) return;
		event.preventDefault();
		event.stopPropagation();
		let at: string | undefined;
		if ('kind' in target) at = target.at;
		else {
			const [year, month, date] = target.day.split('-').map(Number);
			at = workspaceScheduleMoveToDate(item.at, new CalendarDate(year, month, date), timeZone);
		}
		if (!at || at === item.at) return;
		if (Date.parse(at) <= Date.now()) {
			showToast(m.calendar_past_date(), 'error');
			return;
		}
		void move(item, at);
	}
	async function move(item: CalendarPost, at: string) {
		moving = item.key;
		try {
			await rescheduleVariant(item.publication, item.rendition.id, at);
			const title = postText(item.publication, item.rendition) || m.common_untitled_post();
			showToast(
				m.calendar_rescheduled({
					title: title.length > 40 ? `${title.slice(0, 40)}…` : title,
					date: new Date(at).toLocaleString(getLocaleTag(), {
						dateStyle: 'medium',
						timeStyle: 'short',
						timeZone
					})
				}),
				'success'
			);
		} catch (error) {
			showToast(toUserMessage(error, m.calendar_reschedule_failed()), 'error');
		} finally {
			moving = '';
		}
	}
	const dropClass = 'ring-2 ring-primary/60 bg-primary/5';
	const inMonth = (day: string) => day.slice(0, 7) === anchor.slice(0, 7);
</script>

{#snippet entry(item: CalendarEntry, compact: boolean)}
	{#if item.kind === 'slot'}
		<a
			href={resolveAppPath(newPostHref(item, timeZone))}
			onclick={onNewPost}
			ondragover={(event) => over(event, item.key, item)}
			ondragleave={() => leave(item.key)}
			ondrop={(event) => drop(event, item)}
			class={[
				dropTarget === item.key && dropClass,
				'flex min-h-8 items-center gap-1 rounded-md border border-dashed px-2 text-xs text-muted-foreground tabular-nums hover:border-primary/50 hover:bg-primary/5 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11'
			]}
			aria-label={m.postmovo_publish_new_at({
				time: formatTime(item.at),
				channel: channelName(accountByID.get(item.accountId))
			})}
			data-testid="calendar-free-slot"
		>
			<ThemeIcon role="add" class="size-3" />{formatTime(item.at)}
		</a>
	{:else}
		{@const name = channelName(
			accountByID.get(item.rendition.social_account_id),
			item.rendition.platform
		)}
		<a
			href={resolveAppPath(`/publications/${encodeURIComponent(item.publication.id)}`)}
			draggable={movable(item)}
			ondragstart={(event) => (movable(item) ? startDrag(event, item) : event.preventDefault())}
			ondragend={endDrag}
			aria-busy={moving === item.key}
			class={[
				'block min-w-0 rounded-md border-s-2 px-2 py-1 text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
				statusClass[item.status],
				movable(item) && 'cursor-grab active:cursor-grabbing',
				(dragging?.key === item.key || moving === item.key) &&
					'opacity-50 motion-safe:animate-pulse'
			]}
			title={`${statusLabel[item.status]()} · ${name}`}
			data-testid="calendar-post"
		>
			<span class="block font-medium text-muted-foreground tabular-nums">{formatTime(item.at)}</span
			>
			<span class={['break-words text-foreground', compact ? 'block truncate' : 'line-clamp-3']}
				>{postText(item.publication, item.rendition) || m.common_untitled_post()}</span
			>
			<span class="sr-only">{statusLabel[item.status]()}, {name}</span>
		</a>
	{/if}
{/snippet}

<div class="flex flex-col gap-4" data-testid="publish-calendar">
	<div class="flex flex-wrap items-center gap-2">
		<Button variant="outline" size="sm" onclick={() => setView({ date: today })}
			>{m.common_today()}</Button
		>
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
		<h2 class="text-sm font-semibold" aria-live="polite">{rangeLabel}</h2>
		<div class="ms-auto inline-flex gap-0.5 rounded-lg border p-0.5" role="group">
			{#each [{ id: 'week', label: m.calendar_week_view }, { id: 'month', label: m.calendar_month_view }] as option (option.id)}
				<button
					type="button"
					aria-pressed={mode === option.id}
					class={[
						'inline-flex min-h-8 items-center rounded-md px-2.5 text-sm font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11',
						mode === option.id
							? 'bg-muted text-foreground'
							: 'text-muted-foreground hover:text-foreground'
					]}
					onclick={() => setView({ range: option.id === 'month' ? 'month' : 'week' })}
					>{option.label()}</button
				>
			{/each}
		</div>
	</div>

	{#if mode === 'week'}
		<ol class="grid gap-2 md:grid-cols-7">
			{#each days as day (day)}
				{@const items = entries.get(day) ?? []}
				<li
					class={[
						'flex min-w-0 flex-col gap-1.5 rounded-xl border p-2 transition-colors md:min-h-64',
						dropTarget === day && dropClass
					]}
					ondragover={(event) => over(event, day, { day })}
					ondragleave={(event) => {
						if (!(
							event.relatedTarget instanceof Node &&
							event.currentTarget.contains(event.relatedTarget)
						))
							leave(day);
					}}
					ondrop={(event) => drop(event, { day })}
				>
					<h3
						class={[
							'flex items-baseline gap-1.5 px-0.5 text-xs font-medium',
							day === today ? 'text-primary' : 'text-muted-foreground'
						]}
						aria-current={day === today ? 'date' : undefined}
					>
						{weekday(day)}
						<span class="text-sm font-semibold tabular-nums">{dayNumber(day)}</span>
					</h3>
					{#each items as item (item.key)}
						{@render entry(item, false)}
					{/each}
				</li>
			{/each}
		</ol>
	{:else}
		<div class="overflow-hidden rounded-xl border">
			<div class="grid grid-cols-7 border-b bg-muted/40" aria-hidden="true">
				{#each weekdays as day (day)}
					<div class="px-2 py-1.5 text-xs font-medium text-muted-foreground">{weekday(day)}</div>
				{/each}
			</div>
			<ol class="grid grid-cols-7">
				{#each days as day (day)}
					{@const items = (entries.get(day) ?? []).filter((item) => item.kind === 'post')}
					<li
						class={[
							'flex min-h-20 min-w-0 flex-col gap-1 border-e border-b p-1 sm:min-h-28 sm:p-1.5 [&:nth-child(7n)]:border-e-0',
							!inMonth(day) && 'bg-muted/30',
							dropTarget === day && dropClass
						]}
						ondragover={(event) => over(event, day, { day })}
						ondragleave={(event) => {
							if (!(
								event.relatedTarget instanceof Node &&
								event.currentTarget.contains(event.relatedTarget)
							))
								leave(day);
						}}
						ondrop={(event) => drop(event, { day })}
					>
						<button
							type="button"
							class={[
								'flex size-6 items-center justify-center self-start rounded-full text-xs tabular-nums focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
								day === today
									? 'bg-primary font-semibold text-primary-foreground'
									: inMonth(day)
										? 'text-foreground hover:bg-muted'
										: 'text-muted-foreground hover:bg-muted'
							]}
							aria-current={day === today ? 'date' : undefined}
							onclick={() => setView({ date: day, range: 'week' })}>{dayNumber(day)}</button
						>
						<div class="hidden min-w-0 flex-col gap-1 sm:flex">
							{#each items.slice(0, monthCellLimit) as item (item.key)}
								{@render entry(item, true)}
							{/each}
						</div>
						{#if items.length > 0}
							<!-- Phones show a day's count; wider screens list the first posts. -->
							<button
								type="button"
								class="self-start rounded px-1 text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none sm:hidden"
								onclick={() => setView({ date: day, range: 'week' })}
								>{m.calendar_day_posts_summary({ count: items.length })}</button
							>
						{/if}
						{#if items.length > monthCellLimit}
							<button
								type="button"
								class="hidden self-start rounded px-1 text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none sm:block"
								onclick={() => setView({ date: day, range: 'week' })}
								>{m.scratchpad_more_day({ count: items.length - monthCellLimit })}</button
							>
						{/if}
					</li>
				{/each}
			</ol>
		</div>
	{/if}

	<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
		{#each ['queued', 'published', 'failed'] as const as status (status)}
			<span class="inline-flex items-center gap-1.5"
				><span class={['size-2.5 rounded-sm', statusSwatch[status]]}></span>{statusLabel[
					status
				]()}</span
			>
		{/each}
		{#if canEdit && mode === 'week'}
			<span class="inline-flex items-center gap-1.5"
				><span class="size-2.5 rounded-sm border border-dashed"
				></span>{m.postmovo_publish_free_slot_legend()}</span
			>
		{/if}
	</div>
</div>
