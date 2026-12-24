<script lang="ts">
	// PostMovo fork: Home, on one three-column grid. Get started (channels, a
	// first post, an AI agent), the scorecard, what goes out next beside the
	// comments waiting for a reply, how to use PostMovo from an agent, and a few
	// templates. Without a channel it is Get started alone.
	import { onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { Sprout } from '@lucide/svelte';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		activityPublicationsInfiniteQueryOptions,
		apiTokensQueryOptions,
		engagementQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import NetworkMark from '#lib/postmovo/network-mark.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { formatSocialAccountName } from '#lib/utils.ts';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { inboxQueryAPI, inboxUnreadQueryOptions, inboxUnreadTotal } from '#lib/query/inbox.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import {
		channelFreeSlotsQueryOptions,
		loadWholeQueue,
		refreshPublishViews
	} from '#lib/postmovo/publish/api.ts';
	import { followGoingOut, tellFailed } from '#lib/postmovo/publish/follow-going-out.svelte.ts';
	import PostThumbnail from '#lib/postmovo/publish/post-thumbnail.svelte';
	import { excerptText, renditionTitle } from '#lib/postmovo/publish/post-title.ts';
	import {
		dayInZone,
		newPostHref,
		queueDays,
		type Publication,
		type Rendition
	} from '#lib/postmovo/publish/queue.ts';
	import { aiConnections } from '#lib/postmovo/integrations/connections.ts';
	import TemplateCard from '#lib/postmovo/templates/template-card.svelte';
	import { openComposerWith } from '#lib/postmovo/templates/open-composer.ts';
	import { catalogTemplates, templateCategories } from '#lib/postmovo/templates/templates.ts';
	import HomeGuide from './home-guide.svelte';
	import HomeStart from './home-start.svelte';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import { greetingFor, hourInZone, nameFromEmail, upNextEntries } from './home.ts';
	import ScoreCard from '#lib/postmovo/scorecard/score-card.svelte';
	import { scorecardQueryOptions } from '#lib/postmovo/scorecard/scorecard.ts';

	const dayMs = 86_400_000;
	const upNextDays = 3;
	const upNextPostsPerDay = 3;
	const commentsShown = 5;

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const timeZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');
	const locale = getLocaleTag();

	let now = $state(Date.now());
	const clock = setInterval(() => (now = Date.now()), 60_000);
	onDestroy(() => clearInterval(clock));
	// Whole hours keep the query key steady, as on the Publish page.
	const slotsFrom = $derived(new Date(Math.floor(now / 3_600_000) * 3_600_000).toISOString());
	const slotsTo = $derived(new Date(Date.parse(slotsFrom) + 7 * dayMs).toISOString());

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const plan = createPlanStanding(() => workspaceId);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const scheduledQuery = createInfiniteQuery(() =>
		activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, 'scheduled', { limit: 100 })
	);
	// The soonest post can be on any page: the server lists the newest first.
	$effect(() => loadWholeQueue(scheduledQuery));
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(workspaceId, slotsFrom, slotsTo),
		enabled: Boolean(workspaceId) && canEdit
	}));
	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const unreadQuery = createQuery(() => inboxUnreadQueryOptions(workspaceId));
	const commentsQuery = createInfiniteQuery(() =>
		engagementQueryOptions(inboxQueryAPI, workspaceId, {
			unreadOnly: true,
			limit: commentsShown
		})
	);
	// Waits for the workspace's time zone so the weeks match the sidebar streak.
	const scorecardQuery = createQuery(() => ({
		...scorecardQueryOptions(workspaceId, timeZone, workspaceCtx.weekStartsOn),
		enabled: Boolean(workspaceId) && settingsLoaded
	}));
	const scorecard = $derived(scorecardQuery.data);

	const postHref = (id: string) => resolveAppPath(`/publications/${encodeURIComponent(id)}`);
	const scheduled = $derived((scheduledQuery.data?.pages ?? []).flatMap((result) => result.items));
	followGoingOut(
		() => scheduled,
		(publication, failed) => {
			refreshPublishViews(publication.workspace_id);
			if (failed) tellFailed(publication, () => void goto(postHref(publication.id)));
		}
	);
	// Get started only asks whether anything was ever published, and only when
	// nothing is scheduled.
	const publishedQuery = createInfiniteQuery(() => ({
		...activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, 'published', { limit: 1 }),
		enabled: Boolean(workspaceId) && scheduledQuery.isSuccess && scheduled.length === 0
	}));
	const publishedPosts = $derived(
		(publishedQuery.data?.pages ?? []).reduce((count, result) => count + result.items.length, 0)
	);
	const standing = createChannelStanding(() => workspaceId);
	// Without a channel the next step is known before the other counts are.
	const startReady = $derived(
		standing.none ||
			(accountsQuery.isSuccess &&
				tokensQuery.isSuccess &&
				scheduledQuery.isSuccess &&
				(scheduled.length > 0 || publishedQuery.isSuccess))
	);
	const days = $derived(
		queueDays<Rendition, Publication>({
			publications: scheduled,
			// A channel the plan locks cannot be posted to, so it offers no time.
			slots: canEdit
				? (slotsQuery.data ?? []).filter((slot) => !plan.locked.has(slot.social_account_id))
				: [],
			timeZone
		})
	);
	const queuePending = $derived(scheduledQuery.isPending || (canEdit && slotsQuery.isPending));
	const toAnswer = $derived(inboxUnreadTotal(unreadQuery.data));
	const comments = $derived(
		(commentsQuery.data?.pages ?? [])
			.flatMap((result) => (result.items ?? []).flatMap((item) => (item ? [item] : [])))
			// Community has no reviews, so a link there would lead nowhere.
			.filter((item) => item.kind !== 'review')
			.slice(0, commentsShown)
	);
	// One starter per kind of post, as Buffer's Home row; three fill the grid.
	const homeTemplates = $derived(
		templateCategories
			.flatMap((category) => {
				const template = catalogTemplates.find((item) => item.category === category);
				return template ? [template] : [];
			})
			.slice(0, 3)
	);
	const goalChannel = $derived(accounts.find((account) => !plan.locked.has(account.id)));
	const goalHref = $derived(
		goalChannel ? `/publications?channel=${encodeURIComponent(goalChannel.id)}` : '/publications'
	);

	const connectedAgents = $derived(aiConnections(tokensQuery.data ?? []).length);

	const greetingKind = $derived(greetingFor(hourInZone(new Date(now), timeZone)));
	const greeting = $derived.by(() => {
		const name = $auth.user?.display_name?.trim() || nameFromEmail($auth.user?.email ?? '');
		if (greetingKind === 'morning') return m.postmovo_home_good_morning({ name });
		if (greetingKind === 'afternoon') return m.postmovo_home_good_afternoon({ name });
		return m.postmovo_home_good_evening({ name });
	});
	const today = $derived(
		new Date(now).toLocaleDateString(locale, {
			weekday: 'short',
			month: 'short',
			day: 'numeric',
			year: 'numeric',
			timeZone
		})
	);

	function dayLabel(day: string) {
		const date = new Date(`${day}T12:00:00Z`);
		const short = date.toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
		if (day === dayInZone(new Date(now), timeZone))
			return m.postmovo_publish_today({ date: short });
		if (day === dayInZone(new Date(now + dayMs), timeZone)) {
			return m.postmovo_publish_tomorrow({ date: short });
		}
		return m.postmovo_publish_day({
			weekday: date.toLocaleDateString(locale, { weekday: 'long', timeZone: 'UTC' }),
			date: short
		});
	}
	function timeLabel(at: string) {
		return new Date(at).toLocaleTimeString(timeLocale(), {
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	function ago(at: string | undefined) {
		if (!at) return '';
		const days = Math.floor((now - Date.parse(at)) / dayMs);
		return new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }).format(-days, 'day');
	}
	function accountName(id: string) {
		const account = accountByID.get(id);
		return account ? destinationAccountLabel(account) : '';
	}
	const upNext = $derived(
		days
			.slice(0, upNextDays)
			.map((day) => ({ day: day.day, entries: upNextEntries(day.entries, upNextPostsPerDay) }))
	);
	function startSlotPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}
</script>

{#snippet rowsPending(height: string)}
	<div class="mt-2 flex flex-col gap-3" aria-hidden="true">
		{#each { length: 3 } as _, index (index)}<Skeleton class={[height, 'rounded-md']} />{/each}
	</div>
{/snippet}

<!-- Near the top: the two sections share one height, and the other may be long. -->
{#snippet nothingHere(icon: ThemeIconRole, text: string)}
	<div class="mx-auto flex max-w-64 flex-col items-center gap-3 py-8 text-center">
		<span
			class="grid size-10 place-items-center rounded-full bg-primary/10 text-primary"
			aria-hidden="true"
		>
			<ThemeIcon role={icon} class="size-5" />
		</span>
		<p class="text-sm text-muted-foreground">{text}</p>
	</div>
{/snippet}

{#snippet sectionHead(icon: ThemeIconRole, title: string, href: string, note = '')}
	<div class="flex min-h-9 items-center gap-2">
		<ThemeIcon role={icon} class="size-4 shrink-0 text-muted-foreground" />
		<h2 class="font-semibold">{title}</h2>
		{#if note}<span class="truncate text-sm text-muted-foreground">· {note}</span>{/if}
		<a
			class="ms-auto flex min-h-11 shrink-0 items-center gap-1 rounded-sm text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:min-h-8"
			href={resolveAppPath(href)}
		>
			{m.sidebar_view_all()}<ThemeIcon role="chevron-right" class="size-3.5" />
		</a>
	</div>
{/snippet}

{#snippet onTrack()}
	<span class="rounded-full bg-success px-2 py-0.5 text-xs font-semibold text-success-foreground">
		{m.postmovo_scorecard_on_track()}
	</span>
{/snippet}

{#snippet setGoal()}
	{#if canEdit}
		<a
			href={resolveAppPath(goalHref)}
			class="inline-flex items-center rounded-sm text-sm font-medium text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		>
			{m.postmovo_goal_set()}
		</a>
	{/if}
{/snippet}

{#snippet scoreDelta()}
	{@const delta = scorecard?.comment_score?.delta ?? 0}
	{#if delta !== 0}
		<span
			class={[
				'rounded-full px-2 py-0.5 text-xs font-semibold tabular-nums',
				delta > 0 ? 'bg-success text-success-foreground' : 'bg-muted text-muted-foreground'
			]}
		>
			{delta > 0 ? `+${delta}` : `−${-delta}`}
		</span>
	{/if}
{/snippet}

<!-- The same frame as every other page, so titles start at one edge. -->
<div data-slot="page-container" data-theme-content style="gap: 1.5rem" data-testid="postmovo-home">
	<header class="flex flex-col gap-1">
		<h1 data-app-title class="text-2xl font-semibold" data-testid="home-greeting">{greeting}</h1>
		<p class="text-sm text-muted-foreground">{today}</p>
	</header>

	<HomeStart
		ready={startReady}
		channels={accounts}
		canConnect={Boolean(workspace?.can_connect)}
		{canEdit}
		scheduled={scheduled.length}
		posts={scheduled.length + publishedPosts}
		{connectedAgents}
	/>

	{#if accountsQuery.isPending && !standing.some}
		<Skeleton class="h-96 rounded-xl" aria-hidden="true" />
	{:else if accountsQuery.isPending}
		<div class="grid grid-cols-1 gap-2 sm:gap-4 lg:grid-cols-3" aria-hidden="true">
			{#each { length: 3 } as _, index (index)}<Skeleton class="h-16 rounded-xl lg:h-22" />{/each}
		</div>
	{:else if accounts.length > 0}
		<div class="grid grid-cols-1 gap-2 sm:gap-4 lg:grid-cols-3" data-testid="home-scorecard">
			<ScoreCard
				icon="repeat"
				tone="bg-success text-success-foreground"
				value={scorecard ? String(scorecard.streak.weeks) : '–'}
				label={m.postmovo_scorecard_streak()}
				hint={m.postmovo_scorecard_streak_hint()}
				badge={scorecard?.streak.on_track ? onTrack : undefined}
			>
				{#snippet mark()}<Sprout class="size-5" aria-hidden="true" />{/snippet}
			</ScoreCard>
			<ScoreCard
				icon="calendar"
				tone="bg-warning text-warning-foreground"
				value={scorecard?.posting_goal
					? `${scorecard.posting_goal.percent}%`
					: scorecard && canEdit
						? ''
						: '–'}
				label={m.postmovo_scorecard_goal()}
				hint={m.postmovo_scorecard_goal_hint()}
				badge={scorecard && !scorecard.posting_goal ? setGoal : undefined}
			/>
			<ScoreCard
				icon="communications"
				tone="bg-primary/10 text-primary"
				value={scorecard?.comment_score ? String(scorecard.comment_score.score) : '–'}
				label={m.postmovo_scorecard_comment_score()}
				hint={m.postmovo_scorecard_comment_score_hint()}
				badge={scoreDelta}
			/>
		</div>

		<div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
			<section
				class="flex flex-col rounded-xl border bg-card p-5 lg:col-span-2"
				aria-label={m.sidebar_up_next()}
				data-testid="home-up-next"
			>
				{@render sectionHead('calendar', m.sidebar_up_next(), '/publications')}
				<div class="mt-2 flex flex-1 flex-col gap-2">
					{#each upNext as day (day.day)}
						<h3 class="mt-2 text-sm font-medium text-muted-foreground first:mt-0">
							{dayLabel(day.day)}
						</h3>
						{#each day.entries as entry (entry.key)}
							{#if entry.kind === 'post'}
								{@const account = accountByID.get(entry.rendition.social_account_id)}
								<a
									href={postHref(entry.publication.id)}
									class="flex items-center gap-3 rounded-md border p-3 hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
								>
									<SocialAccountAvatar
										name={account ? destinationAccountLabel(account) : ''}
										platform={entry.rendition.platform}
										avatarUrl={account?.account_avatar_url}
										size="sm"
									/>
									<span class="min-w-0 flex-1">
										<span class="block truncate text-xs text-muted-foreground">
											{timeLabel(entry.at)} · {accountName(entry.rendition.social_account_id)}
										</span>
										<span class="block truncate text-sm">
											{renditionTitle(entry.rendition) ||
												excerptText(entry.publication, entry.rendition)}
										</span>
									</span>
									<PostThumbnail
										publication={entry.publication}
										renditions={[entry.rendition]}
										class="size-10 rounded-md!"
									/>
								</a>
							{:else}
								{@const account = accountByID.get(entry.accountId)}
								<a
									href={resolveAppPath(newPostHref(entry, timeZone))}
									onclick={startSlotPost}
									class="flex min-h-11 items-center gap-3 rounded-md border border-dashed px-3 py-2 text-sm text-muted-foreground hover:border-primary/50 hover:bg-primary/5 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
								>
									{#if account}
										<SocialAccountAvatar
											name={destinationAccountLabel(account)}
											platform={account.platform}
											avatarUrl={account.account_avatar_url}
											size="sm"
										/>
									{/if}
									<span class="min-w-0 flex-1 truncate">
										{timeLabel(
											entry.at
										)}{#if account}{` · ${formatSocialAccountName(account.account_username, account.platform, account.alias) || accountName(entry.accountId)}`}{/if}
									</span>
									<span class="flex shrink-0 items-center gap-1 font-medium">
										<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
									</span>
								</a>
							{/if}
						{/each}
					{:else}
						{#if queuePending}
							{@render rowsPending('h-11')}
						{:else}
							{@render nothingHere(
								'calendar',
								scheduledQuery.isError
									? toUserMessage(scheduledQuery.error, m.load_failed_app_state())
									: m.postmovo_home_up_next_empty()
							)}
						{/if}
					{/each}
				</div>
			</section>

			<section
				class="flex flex-col rounded-xl border bg-card p-5"
				aria-label={m.postmovo_nav_community()}
				data-testid="home-comments"
			>
				{@render sectionHead(
					'communications',
					m.postmovo_nav_community(),
					'/community',
					toAnswer > 0 ? m.postmovo_home_unanswered({ count: toAnswer }) : ''
				)}
				<div class="mt-2 flex flex-1 flex-col gap-2">
					{#each comments as comment (comment.id)}
						{@const account = accountByID.get(comment.social_account_id)}
						<a
							href={resolveAppPath(
								comment.kind === 'mention' ? '/community?tab=mentions' : '/community'
							)}
							class="rounded-md border p-3 hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						>
							<span class="flex items-center gap-2 text-xs text-muted-foreground">
								{#if account}
									<NetworkMark platform={account.platform} class="size-4 shrink-0" />
								{/if}
								<span class="truncate">
									{comment.author_handle
										? `@${comment.author_handle.replace(/^@/, '')}`
										: comment.author_name}
								</span>
								· {ago(comment.remote_created_at || comment.created_at)}
							</span>
							<span class="mt-1 line-clamp-2 block text-sm">{comment.body}</span>
						</a>
					{:else}
						{#if commentsQuery.isPending}
							{@render rowsPending('h-20')}
						{:else}
							{@render nothingHere(
								commentsQuery.isError ? 'communications' : 'check',
								commentsQuery.isError
									? toUserMessage(commentsQuery.error, m.load_failed_inbox())
									: m.postmovo_home_comments_empty()
							)}
						{/if}
					{/each}
				</div>
			</section>
		</div>
	{/if}

	{#if accounts.length > 0}<HomeGuide {connectedAgents} />{/if}

	{#if accounts.length > 0 && canEdit}
		<section aria-label={m.common_templates()} data-testid="home-templates">
			{@render sectionHead('file', m.common_templates(), '/create?tab=templates')}
			<div class="mt-2 grid grid-cols-1 gap-4 lg:grid-cols-3">
				{#each homeTemplates as template (template.id)}
					<TemplateCard
						icon={template.icon}
						title={template.title()}
						text={template.text()}
						onopen={() => void openComposerWith(template.text())}
					/>
				{/each}
			</div>
		</section>
	{/if}
</div>
