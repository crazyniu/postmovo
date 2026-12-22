<script lang="ts">
	// PostMovo fork: the comment score as a ring beside Community's title. The
	// popover breaks it into the three parts it is made of and says how to
	// raise it. Hidden while no comments came in during the last 30 days.
	import { createQuery } from '@tanstack/svelte-query';
	import * as Popover from '@openpost/ui/components/popover';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { formatWait, scoreParts, scorecardQueryOptions } from './scorecard.ts';

	let { unanswered = 0 }: { unanswered?: number } = $props();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const timeZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');
	const query = createQuery(() => ({
		...scorecardQueryOptions(workspaceId, timeZone, workspaceCtx.weekStartsOn),
		enabled: Boolean(workspaceId) && settingsLoaded
	}));
	const score = $derived(query.data?.comment_score);
	const parts = $derived(score ? scoreParts(score) : undefined);

	// The ring: a 36px circle whose stroke fills with the score.
	const radius = 15;
	const circumference = 2 * Math.PI * radius;
</script>

{#snippet part(label: string, share: number, value: string)}
	<div class="grid grid-cols-[7rem_1fr_auto] items-center gap-3 text-sm">
		<span class="text-muted-foreground">{label}</span>
		<span class="h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden="true">
			<span class="block h-full rounded-full bg-primary" style:width="{Math.round(share * 100)}%"
			></span>
		</span>
		<span class="text-end font-medium tabular-nums">{value}</span>
	</div>
{/snippet}

{#if score && parts}
	<Popover.Root>
		<Popover.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					type="button"
					class="relative inline-grid size-9 shrink-0 place-items-center rounded-full align-middle focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
					aria-label={m.postmovo_score_open({ score: score.score })}
					data-testid="comment-score-ring"
				>
					<svg viewBox="0 0 36 36" class="absolute inset-0 size-full -rotate-90" aria-hidden="true">
						<circle cx="18" cy="18" r={radius} fill="none" stroke-width="3" class="stroke-muted" />
						<circle
							cx="18"
							cy="18"
							r={radius}
							fill="none"
							stroke-width="3"
							stroke-linecap="round"
							class="stroke-primary"
							stroke-dasharray={circumference}
							stroke-dashoffset={circumference * (1 - score.score / 100)}
						/>
					</svg>
					<span class="text-xs font-semibold tabular-nums">{score.score}</span>
				</button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content align="start" class="w-80" data-testid="comment-score-popover">
			<p class="text-sm font-normal text-muted-foreground">
				{m.postmovo_scorecard_comment_score()}
			</p>
			<p class="text-2xl font-semibold tabular-nums">
				{score.score}
				{#if score.delta}
					<span
						class={[
							'ms-1 align-middle text-xs font-semibold',
							score.delta > 0 ? 'text-success-foreground' : 'text-muted-foreground'
						]}>{score.delta > 0 ? `+${score.delta}` : `−${-score.delta}`}</span
					>
				{/if}
			</p>
			<p class="mt-1 text-sm font-normal text-muted-foreground">
				{m.postmovo_scorecard_comment_score_hint()}
			</p>
			<div class="mt-4 flex flex-col gap-3 font-normal">
				{@render part(m.postmovo_score_response_rate(), parts.rate, `${score.response_rate}%`)}
				{@render part(
					m.postmovo_score_response_time(),
					parts.speed,
					score.median_response_minutes === undefined
						? '–'
						: formatWait(score.median_response_minutes)
				)}
				{@render part(
					m.postmovo_score_consistency(),
					parts.consistency,
					m.postmovo_score_days({ days: score.active_days })
				)}
			</div>
			{#if unanswered > 0}
				<p class="mt-4 text-sm font-normal">
					{unanswered === 1
						? m.postmovo_score_raise_one()
						: m.postmovo_score_raise({ count: unanswered })}
				</p>
			{/if}
		</Popover.Content>
	</Popover.Root>
{/if}
