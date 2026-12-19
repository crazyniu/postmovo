<script lang="ts">
	// PostMovo fork: Buffer's Home. A greeting, the setup checklist, the
	// scorecard, what goes out next, comments waiting for a reply and a few
	// templates. Everything links into Publish, Community and Create.
	import { onDestroy, type Snippet } from 'svelte';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		activityPublicationsInfiniteQueryOptions,
		apiTokensQueryOptions,
		engagementQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { inboxQueryAPI, inboxUnreadQueryOptions, inboxUnreadTotal } from '#lib/query/inbox.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { channelFreeSlotsQueryOptions } from '#lib/postmovo/publish/api.ts';
	import {
		dayInZone,
		newPostHref,
		postText,
		queueDays,
		type Publication,
		type Rendition
	} from '#lib/postmovo/publish/queue.ts';
	import { aiConnections } from '#lib/postmovo/integrations/connections.ts';
	import TemplateCard from '#lib/postmovo/templates/template-card.svelte';
	import { openComposerWith } from '#lib/postmovo/templates/open-composer.ts';
	import { catalogTemplates, templateCategories } from '#lib/postmovo/templates/templates.ts';
	import {
		greetingFor,
		hourInZone,
		nextSetupStep,
		setupSteps,
		upNextEntries,
		type SetupStep
	} from './home.ts';
	import { scorecardQueryOptions } from './scorecard.ts';

	const dayMs = 86_400_000;
	const upNextDays = 3;
	const upNextPostsPerDay = 3;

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
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const scheduledQuery = createInfiniteQuery(() =>
		activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, 'scheduled', { limit: 100 })
	);
	const publishedQuery = createInfiniteQuery(() =>
		activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, 'published', { limit: 1 })
	);
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(workspaceId, slotsFrom, slotsTo),
		enabled: Boolean(workspaceId) && canEdit
	}));
	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const unreadQuery = createQuery(() => inboxUnreadQueryOptions(workspaceId));
	const commentsQuery = createInfiniteQuery(() =>
		engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind: 'comment',
			unreadOnly: true,
			limit: 3
		})
	);
	// Waits for the workspace's time zone so the weeks match the sidebar streak.
	const scorecardQuery = createQuery(() => ({
		...scorecardQueryOptions(workspaceId, timeZone, workspaceCtx.weekStartsOn),
		enabled: Boolean(workspaceId) && settingsLoaded
	}));
	const scorecard = $derived(scorecardQuery.data);

	const scheduled = $derived((scheduledQuery.data?.pages ?? []).flatMap((result) => result.items));
	const days = $derived(
		queueDays<Rendition, Publication>({
			publications: scheduled,
			slots: canEdit ? (slotsQuery.data ?? []) : [],
			timeZone
		})
	);
	const toAnswer = $derived(inboxUnreadTotal(unreadQuery.data));
	const comments = $derived(
		(commentsQuery.data?.pages ?? [])
			.flatMap((result) => (result.items ?? []).flatMap((item) => (item ? [item] : [])))
			.slice(0, 3)
	);
	// One starter per kind of post, as Buffer's Home row.
	const homeTemplates = $derived(
		templateCategories.flatMap((category) => {
			const template = catalogTemplates.find((item) => item.category === category);
			return template ? [template] : [];
		})
	);
	const goalHref = $derived(
		accounts[0] ? `/publications?channel=${encodeURIComponent(accounts[0].id)}` : '/publications'
	);

	// Setup: done steps come from the data, so the list stays true after a reload.
	const done = $derived(
		new Set<SetupStep>([
			...(accounts.length > 0 ? (['channel'] as const) : []),
			...(scheduled.length > 0 || (publishedQuery.data?.pages[0]?.total ?? 0) > 0
				? (['post'] as const)
				: []),
			...(aiConnections(tokensQuery.data ?? []).length > 0 ? (['claude'] as const) : []),
			...((slotsQuery.data ?? []).length > 0 ? (['times'] as const) : [])
		])
	);
	const setupLoaded = $derived(
		accountsQuery.isSuccess && scheduledQuery.isSuccess && tokensQuery.isSuccess
	);
	const dismissKey = $derived(`postmovo.home.setup-dismissed.${workspaceId}`);
	// Read per workspace; dismissing overrides it until the workspace changes.
	let dismissed = $derived(localStorage.getItem(dismissKey) === '1');
	let chosen = $state<SetupStep | null>(null);
	const openStep = $derived(chosen && !done.has(chosen) ? chosen : nextSetupStep(done));
	const showSetup = $derived(setupLoaded && canEdit && !dismissed && openStep !== null);
	function dismissSetup() {
		localStorage.setItem(dismissKey, '1');
		dismissed = true;
	}

	type StepCopy = { label: string; body: string; action: string; href: string };
	function stepCopy(step: SetupStep): StepCopy {
		switch (step) {
			case 'channel':
				return {
					label: m.postmovo_sidebar_connect_channel(),
					body: m.postmovo_home_step_channel_body(),
					action: m.postmovo_sidebar_connect_channel(),
					href: '/accounts'
				};
			case 'post':
				return {
					label: m.postmovo_home_step_post(),
					body: m.postmovo_home_step_post_body(),
					action: m.common_create_post(),
					href: '/'
				};
			case 'claude':
				return {
					label: m.postmovo_home_step_claude(),
					body: m.postmovo_home_step_claude_body(),
					action: m.postmovo_home_step_claude(),
					href: '/settings?tab=integrations'
				};
			case 'times':
				return {
					label: m.postmovo_home_step_times(),
					body: m.postmovo_home_step_times_body(),
					action: m.settings_posting_schedule(),
					href: accounts[0] ? `/channels/${encodeURIComponent(accounts[0].id)}` : '/accounts'
				};
		}
	}

	const greetingKind = $derived(greetingFor(hourInZone(new Date(now), timeZone)));
	const greeting = $derived.by(() => {
		const name = $auth.user?.display_name?.trim() || $auth.user?.username || '';
		if (greetingKind === 'morning') return m.postmovo_home_good_morning({ name });
		if (greetingKind === 'afternoon') return m.postmovo_home_good_afternoon({ name });
		return m.postmovo_home_good_evening({ name });
	});
	const greetingEmoji = $derived(
		greetingKind === 'morning' ? '🌅' : greetingKind === 'afternoon' ? '☀️' : '🌙'
	);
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
		return date.toLocaleDateString(locale, {
			weekday: 'long',
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
	function timeLabel(at: string) {
		return new Date(at).toLocaleTimeString(locale, {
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
	const firstLoad = $derived(accountsQuery.isPending);
</script>

{#snippet sectionHead(icon: ThemeIconRole, title: string, href: string, note = '')}
	<div class="flex items-center gap-2 px-4 pt-4 pb-3">
		<ThemeIcon role={icon} class="size-4 text-muted-foreground" />
		<h2 class="font-semibold">{title}</h2>
		{#if note}<span class="text-sm text-muted-foreground">· {note}</span>{/if}
		<a
			class="ms-auto flex items-center gap-1 rounded-sm text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			href={resolveAppPath(href)}
		>
			{m.sidebar_view_all()}<ThemeIcon role="chevron-right" class="size-3.5" />
		</a>
	</div>
{/snippet}

{#snippet scoreCard(
	icon: ThemeIconRole,
	tone: string,
	value: string,
	label: string,
	hint: string,
	badge?: Snippet
)}
	<div class="flex items-center gap-3 rounded-lg border bg-card p-4">
		<span class={['grid size-10 shrink-0 place-items-center rounded-md', tone]}>
			<ThemeIcon role={icon} class="size-5" />
		</span>
		<span class="min-w-0">
			<span class="flex flex-wrap items-center gap-2">
				<span class="text-xl font-semibold tabular-nums">{value}</span>
				{@render badge?.()}
			</span>
			<span class="flex items-center gap-1 text-sm text-muted-foreground">
				{label}
				<Tip {label} {hint} side="top">
					{#snippet trigger(tipProps)}
						<button
							{...tipProps}
							type="button"
							class="grid size-5 place-items-center rounded-full hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-8"
							aria-label={hint}
						>
							<ProtectedIcon icon="info" class="size-3.5" />
						</button>
					{/snippet}
				</Tip>
			</span>
		</span>
	</div>
{/snippet}

{#snippet onTrack()}
	<span
		class="rounded-full bg-success/15 px-2 py-0.5 text-xs font-semibold text-success-foreground"
	>
		{m.postmovo_scorecard_on_track()}
	</span>
{/snippet}

{#snippet setGoal()}
	{#if canEdit}
		<a
			href={resolveAppPath(goalHref)}
			class="rounded-sm text-sm font-medium text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
				delta > 0 ? 'bg-success/15 text-success-foreground' : 'bg-muted text-muted-foreground'
			]}
		>
			{delta > 0 ? `+${delta}` : `−${-delta}`}
		</span>
	{/if}
{/snippet}

<div
	class="mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-6 md:px-8"
	data-testid="postmovo-home"
>
	<header class="flex items-center gap-3">
		<span
			class="grid size-10 shrink-0 place-items-center rounded-lg bg-muted text-xl"
			aria-hidden="true">{greetingEmoji}</span
		>
		<div class="min-w-0">
			<h1 data-app-title class="truncate text-xl font-semibold">{greeting}</h1>
			<p class="text-sm text-muted-foreground">{today}</p>
		</div>
	</header>

	{#if !firstLoad && accounts.length === 0}
		<section
			class="flex flex-col items-center gap-3 rounded-lg border bg-card px-6 py-12 text-center"
		>
			<span class="grid size-16 place-items-center rounded-full bg-muted">
				<ThemeIcon role="plugin" class="size-7" />
			</span>
			<h2 class="text-lg font-semibold">{m.postmovo_sidebar_connect_channel()}</h2>
			<p class="max-w-md text-sm text-muted-foreground">{m.postmovo_home_step_channel_body()}</p>
			{#if workspace?.can_connect}
				<Button variant="focal" href={resolveAppPath('/accounts')}
					>{m.postmovo_sidebar_connect_channel()}</Button
				>
			{/if}
		</section>
	{:else}
		{#if showSetup && openStep}
			{@const open = stepCopy(openStep)}
			<section class="rounded-lg border bg-card" aria-labelledby="home-setup">
				<div class="flex items-center gap-2 px-4 pt-4">
					<h2 id="home-setup" class="font-semibold">{m.postmovo_home_setup_title()}</h2>
					<span class="ms-auto text-sm whitespace-nowrap text-muted-foreground">
						{m.postmovo_home_setup_progress({ done: done.size, total: setupSteps.length })}
					</span>
					<Button
						variant="ghost"
						size="icon"
						onclick={dismissSetup}
						aria-label={m.common_dismiss()}
					>
						<ThemeIcon role="close" class="size-4" />
					</Button>
				</div>
				<div class="flex flex-col gap-4 p-4 md:flex-row">
					<ul class="flex flex-col gap-1 md:w-72 md:shrink-0">
						{#each setupSteps as step (step)}
							{@const isDone = done.has(step)}
							<li>
								<button
									type="button"
									class={[
										'flex min-h-10 w-full items-center gap-3 rounded-md px-3 text-start text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
										step === openStep && 'bg-muted font-medium',
										isDone && 'text-muted-foreground line-through'
									]}
									disabled={isDone}
									aria-current={step === openStep ? 'step' : undefined}
									onclick={() => (chosen = step)}
								>
									{#if isDone}
										<span
											class="grid size-5 place-items-center rounded-full bg-success text-success-foreground"
										>
											<ThemeIcon role="check" class="size-3" />
										</span>
									{:else}
										<span class="size-5 rounded-full border-2" aria-hidden="true"></span>
									{/if}
									{stepCopy(step).label}
								</button>
							</li>
						{/each}
					</ul>
					<div class="flex-1 rounded-md bg-muted/50 p-5">
						<h3 class="font-semibold">{open.label}</h3>
						<p class="mt-1 mb-4 max-w-xl text-sm text-muted-foreground">{open.body}</p>
						<Button variant="focal" href={resolveAppPath(open.href)}>{open.action}</Button>
					</div>
				</div>
			</section>
		{/if}

		<div class="grid grid-cols-1 gap-4 sm:grid-cols-3" data-testid="home-scorecard">
			{@render scoreCard(
				'growth',
				'bg-success/15 text-success-foreground',
				scorecard ? String(scorecard.streak.weeks) : '–',
				m.postmovo_scorecard_streak(),
				m.postmovo_scorecard_streak_hint(),
				scorecard?.streak.on_track ? onTrack : undefined
			)}
			{@render scoreCard(
				'calendar',
				'bg-warning/15 text-warning-foreground',
				scorecard?.posting_goal ? `${scorecard.posting_goal.percent}%` : '–',
				m.postmovo_scorecard_goal(),
				m.postmovo_scorecard_goal_hint(),
				scorecard && !scorecard.posting_goal ? setGoal : undefined
			)}
			{@render scoreCard(
				'communications',
				'bg-primary/10 text-primary',
				scorecard?.comment_score ? String(scorecard.comment_score.score) : '–',
				m.postmovo_scorecard_comment_score(),
				m.postmovo_scorecard_comment_score_hint(),
				scoreDelta
			)}
		</div>

		<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
			<section class="rounded-lg border bg-card" aria-label={m.sidebar_up_next()}>
				{@render sectionHead('calendar', m.sidebar_up_next(), '/publications')}
				<div class="flex flex-col gap-2 px-4 pb-4">
					{#each upNext as day (day.day)}
						<h3 class="mt-2 text-sm font-medium text-muted-foreground">{dayLabel(day.day)}</h3>
						{#each day.entries as entry (entry.key)}
							{#if entry.kind === 'post'}
								{@const account = accountByID.get(entry.rendition.social_account_id)}
								<a
									href={resolveAppPath(`/publications/${encodeURIComponent(entry.publication.id)}`)}
									class="flex items-center gap-3 rounded-md border p-3 hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
								>
									<SocialAccountAvatar
										name={account ? destinationAccountLabel(account) : ''}
										platform={entry.rendition.platform}
										avatarUrl={account?.account_avatar_url}
										size="sm"
									/>
									<span class="min-w-0 flex-1">
										<span class="block text-xs text-muted-foreground">
											{timeLabel(entry.at)} · {accountName(entry.rendition.social_account_id)}
										</span>
										<span class="block truncate text-sm">
											{postText(entry.publication, entry.rendition)}
										</span>
									</span>
								</a>
							{:else}
								{@const account = accountByID.get(entry.accountId)}
								<a
									href={resolveAppPath(newPostHref(entry, timeZone))}
									onclick={startSlotPost}
									class="flex min-h-11 items-center justify-center gap-2 rounded-md border border-dashed text-sm text-muted-foreground hover:bg-muted/40 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
									title={account ? destinationAccountLabel(account) : undefined}
								>
									{#if account}
										<PlatformIcon platform={account.platform} class="size-4" />
									{/if}
									{m.common_create_post()} · {timeLabel(entry.at)}
								</a>
							{/if}
						{/each}
					{:else}
						<p class="py-6 text-center text-sm text-muted-foreground">
							{m.postmovo_home_up_next_empty()}
						</p>
					{/each}
				</div>
			</section>

			<section class="rounded-lg border bg-card" aria-label={m.common_comments()}>
				{@render sectionHead(
					'communications',
					m.common_comments(),
					'/community',
					toAnswer > 0 ? m.postmovo_home_unanswered({ count: toAnswer }) : ''
				)}
				<div class="flex flex-col gap-2 px-4 pb-4">
					{#each comments as comment (comment.id)}
						{@const account = accountByID.get(comment.social_account_id)}
						<a
							href={resolveAppPath('/community')}
							class="rounded-md border p-3 hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						>
							<span class="flex items-center gap-2 text-xs text-muted-foreground">
								{#if account}
									<PlatformIcon platform={account.platform} class="size-4 shrink-0" />
								{/if}
								<span class="truncate">
									{comment.author_handle ? `@${comment.author_handle}` : comment.author_name}
								</span>
								· {ago(comment.remote_created_at || comment.created_at)}
							</span>
							<span class="mt-1 line-clamp-2 block text-sm">{comment.body}</span>
						</a>
					{:else}
						<p class="py-6 text-center text-sm text-muted-foreground">
							{m.postmovo_home_comments_empty()}
						</p>
					{/each}
				</div>
			</section>
		</div>

		{#if canEdit}
			<section class="rounded-lg border bg-card" aria-label={m.common_templates()}>
				{@render sectionHead('file', m.common_templates(), '/create')}
				<div class="grid grid-cols-1 gap-3 px-4 pb-4 sm:grid-cols-2 lg:grid-cols-4">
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
	{/if}
</div>
