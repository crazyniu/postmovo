<script lang="ts">
	// PostMovo fork: Buffer's streak beside the logo: a sprout with the count of
	// weeks in a row with a post sent. The popover shows the count, the last
	// weeks and what keeps the streak going, and can share it as a post.
	import { Sprout } from '@lucide/svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { openComposerWith } from '../templates/open-composer.ts';
	import { hasStreakHistory, scorecardQueryOptions, streakState, weekEndDay } from './scorecard.ts';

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
	function share() {
		if (!streak) return;
		open = false;
		onnavigate();
		void openComposerWith(m.postmovo_streak_share_text({ weeks: streak.weeks }));
	}
</script>

{#if streak}
	<Popover.Root bind:open>
		<Popover.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					type="button"
					class={[
						'relative flex size-9 shrink-0 items-center justify-center rounded-lg bg-sidebar-accent/60 group-data-[collapsible=icon]:hidden hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none data-[state=open]:bg-sidebar-accent [@media(pointer:coarse)]:size-11',
						streak.on_track ? 'text-success-foreground' : 'text-muted-foreground'
					]}
					aria-label={m.postmovo_streak_title({ weeks: streak.weeks })}
					title={m.postmovo_streak_title({ weeks: streak.weeks })}
					data-testid="sidebar-streak"
				>
					<Sprout class="size-5" aria-hidden="true" />
					<span
						class="absolute end-0 bottom-0 grid h-4 min-w-4 place-items-center rounded-full bg-primary/15 px-1 text-[10px] leading-none font-semibold text-foreground tabular-nums"
						aria-hidden="true">{streak.weeks}</span
					>
				</button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content
			align="center"
			collisionPadding={12}
			class="w-80 overflow-hidden p-2"
			data-testid="sidebar-streak-popover"
		>
			<div class="relative h-20 overflow-hidden rounded-lg bg-primary/10" aria-hidden="true">
				<span class="absolute -end-6 -top-10 size-36 rounded-full bg-primary/15"></span>
				<span class="absolute start-6 top-4 size-1.5 rounded-full bg-primary/50"></span>
				<span class="absolute start-16 top-10 size-1 rounded-full bg-success"></span>
				<span class="absolute end-10 bottom-3 size-1.5 rounded-full bg-success"></span>
			</div>
			<div class="-mt-12 flex flex-col items-center px-2 pb-2 text-center">
				<span class="relative">
					<span
						class={[
							'grid size-24 place-items-center rounded-full border-2 border-foreground/80 text-4xl font-semibold tabular-nums',
							streak.on_track
								? 'bg-success text-success-foreground'
								: 'bg-card text-muted-foreground'
						]}
						aria-hidden="true">{streak.weeks}</span
					>
					<span
						class="absolute -end-1 bottom-0 grid size-8 place-items-center rounded-full border-2 border-foreground/80 bg-card"
						aria-hidden="true"
					>
						<Sprout class="size-4" />
					</span>
				</span>
				<h3 class="mt-3 text-xl font-semibold">
					{m.postmovo_streak_title({ weeks: streak.weeks })}
				</h3>
				<p class="mt-1 text-sm text-muted-foreground">{message}</p>
				{#if hasStreakHistory(streak)}
					<ol class="mt-4 grid w-full grid-cols-5 gap-2">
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
				{/if}
				<p class="mt-3 text-sm">
					{goal
						? m.postmovo_streak_this_week_goal({ sent: streak.this_week, goal: goal.goal })
						: m.postmovo_streak_this_week({ sent: streak.this_week })}
				</p>
				{#if canEdit}
					<div class="mt-4 flex flex-wrap items-center justify-center gap-2">
						<Button variant="focal" href={resolveAppPath('/')} onclick={newPost}>
							{m.workflows_schedule()}
						</Button>
						{#if streak.weeks > 0}
							<Button
								variant="outline"
								size="icon"
								aria-label={m.postmovo_streak_share()}
								title={m.postmovo_streak_share()}
								onclick={share}
								data-testid="sidebar-streak-share"
							>
								<ThemeIcon role="share" class="size-4" />
							</Button>
						{/if}
						{#if !goal}
							<Button variant="ghost" href={resolveAppPath(goalHref)} onclick={setGoal}>
								{m.postmovo_goal_set()}
							</Button>
						{/if}
					</div>
				{/if}
			</div>
		</Popover.Content>
	</Popover.Root>
{/if}
