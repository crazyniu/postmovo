<script lang="ts">
	// How regularly this workspace posts and answers.
	import { createQuery } from '@tanstack/svelte-query';
	import * as Card from '@openpost/ui/components/card';
	import { Badge } from '@openpost/ui/components/badge';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { withSign } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ScoreCard from './score-card.svelte';
	import { scorecardQueryOptions } from './scorecard.ts';

	let {
		goalChannelId
	}: {
		/** Where a first posting goal is set; without one there is no link to it. */
		goalChannelId?: string;
	} = $props();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	// Waits for the workspace's time zone, or the weeks would begin at another hour.
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const query = createQuery(() => ({
		...scorecardQueryOptions(
			workspaceId,
			workspaceCtx.settings.timezone || 'UTC',
			workspaceCtx.weekStartsOn
		),
		enabled: Boolean(workspaceId) && settingsLoaded
	}));
	const score = $derived(query.data);
	const goal = $derived(score?.posting_goal);
	const canSetGoal = $derived(Boolean(score && !goal && goalChannelId));
	const change = $derived(score?.comment_score?.delta ?? 0);
</script>

<Card.Root
	role="region"
	data-slot="home-card"
	aria-label={m.postmovo_home_score()}
	data-testid="home-score"
>
	<div data-slot="score-row">
		<ScoreCard
			icon="repeat"
			value={score ? String(score.streak.weeks) : '–'}
			label={m.postmovo_scorecard_streak()}
			hint={m.postmovo_scorecard_streak_hint()}
		>
			{#if score?.streak.on_track}
				<Badge variant="success">{m.postmovo_scorecard_on_track()}</Badge>
			{/if}
		</ScoreCard>
		<ScoreCard
			icon="calendar"
			value={goal ? `${goal.percent}%` : canSetGoal ? '' : '–'}
			label={m.postmovo_scorecard_goal()}
			hint={m.postmovo_scorecard_goal_hint()}
		>
			{#if canSetGoal}
				<a
					href={resolveAppPath(
						`/queues?channel=${encodeURIComponent(goalChannelId ?? '')}&goal=set`
					)}
					class="font-medium text-primary hover:underline"
					data-testid="home-set-goal">{m.postmovo_goal_set()}</a
				>
			{/if}
		</ScoreCard>
		<ScoreCard
			icon="communications"
			value={score?.comment_score ? String(score.comment_score.score) : '–'}
			label={m.postmovo_scorecard_comment_score()}
			hint={m.postmovo_scorecard_comment_score_hint()}
		>
			{#if change !== 0}
				<Badge variant={change > 0 ? 'success' : 'secondary'}
					>{withSign(change, String(Math.abs(change)))}</Badge
				>
			{/if}
		</ScoreCard>
	</div>
</Card.Root>
