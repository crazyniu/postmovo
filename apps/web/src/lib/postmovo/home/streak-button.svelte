<script lang="ts">
	// PostMovo fork: Buffer's streak beside the logo. The count of weeks in a
	// row with a post sent; the popover shows the last weeks and what keeps the
	// streak going. Hidden until the workspace has sent a post.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { weekEndDay } from './home.ts';
	import { hasStreakHistory, scorecardQueryOptions, streakState } from './scorecard.ts';

	let { goalHref, onnavigate }: { goalHref: string; onnavigate: () => void } = $props();

	const locale = getLocaleTag();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const timeZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');

	const query = createQuery(() => ({
		...scorecardQueryOptions(workspaceId, timeZone, workspaceCtx.weekStartsOn),
		enabled: Boolean(workspaceId) && settingsLoaded
	}));
	const streak = $derived(query.data?.streak);
	const goal = $derived(query.data?.posting_goal);
	const history = $derived(streak?.history ?? []);
	const currentWeek = $derived(history.at(-1)?.week_start ?? '');

	let open = $state(false);

	function weekLabel(weekStart: string) {
		return new Date(`${weekStart}T12:00:00Z`).toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
	const message = $derived.by(() => {
		if (!streak) return '';
		switch (streakState(streak)) {
			case 'on-track':
				return m.postmovo_streak_on_track();
			case 'at-risk':
				return m.postmovo_streak_at_risk({ day: weekEndDay(currentWeek, locale) });
			case 'start':
				return m.postmovo_streak_start();
		}
	});
	function newPost(event: MouseEvent) {
		open = false;
		onnavigate();
		if (!ui.startNewPost()) event.preventDefault();
	}
	function setGoal() {
		open = false;
		onnavigate();
	}
</script>

{#if streak && hasStreakHistory(streak)}
	<Popover.Root bind:open>
		<Popover.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					type="button"
					class={[
						'flex h-8 shrink-0 items-center gap-1 rounded-full px-2 text-sm font-semibold tabular-nums group-data-[collapsible=icon]:hidden hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:h-11',
						streak.on_track ? 'text-success-foreground' : 'text-muted-foreground'
					]}
					aria-label={m.postmovo_streak_title({ weeks: streak.weeks })}
					data-testid="sidebar-streak"
				>
					<ThemeIcon role="growth" class="size-4" />
					{streak.weeks}
				</button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content align="start" class="w-80" data-testid="sidebar-streak-popover">
			<h3 class="font-semibold">{m.postmovo_streak_title({ weeks: streak.weeks })}</h3>
			<p class="mt-1 text-sm text-muted-foreground">{message}</p>
			<ol class="mt-4 grid grid-cols-5 gap-2">
				{#each history as week (week.week_start)}
					{@const current = week.week_start === currentWeek}
					{@const date = weekLabel(week.week_start)}
					<li
						class="flex flex-col items-center gap-1 text-center text-xs text-muted-foreground"
						aria-label={week.sent > 0
							? m.postmovo_streak_week_sent({ date })
							: m.postmovo_streak_week_missed({ date })}
					>
						<span
							class={[
								'grid size-8 place-items-center rounded-full',
								week.sent > 0
									? 'bg-success text-success-foreground'
									: current
										? 'border-2 border-dashed'
										: 'border-2'
							]}
							aria-hidden="true"
						>
							{#if week.sent > 0}<ThemeIcon role="check" class="size-4" />{/if}
						</span>
						<span aria-hidden="true">{current ? m.postmovo_streak_current_week() : date}</span>
					</li>
				{/each}
			</ol>
			<p class="mt-4 text-sm">
				{goal
					? m.postmovo_streak_this_week_goal({ sent: streak.this_week, goal: goal.goal })
					: m.postmovo_streak_this_week({ sent: streak.this_week })}
			</p>
			{#if canEdit}
				<div class="mt-4 flex flex-wrap gap-2">
					<Button size="sm" variant="focal" href={resolveAppPath('/')} onclick={newPost}>
						<ThemeIcon role="add" class="size-4" />
						{m.common_new_post()}
					</Button>
					<Button size="sm" variant="ghost" href={resolveAppPath(goalHref)} onclick={setGoal}>
						{m.postmovo_goal_set()}
					</Button>
				</div>
			{/if}
		</Popover.Content>
	</Popover.Root>
{/if}
