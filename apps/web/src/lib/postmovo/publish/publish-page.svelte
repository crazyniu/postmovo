<script lang="ts">
	// The Posts page: every post as cards, as a table with its numbers, or on
	// the calendar, under one toolbar of search and filters. A click on a post
	// opens its details beside the list.
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		analyticsOverviewQueryOptions,
		publicationReviewInboxQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { Spinner } from '@openpost/ui/components/spinner';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';
	import { readLocalStorage } from '#lib/safe-storage.ts';
	import { showToast } from '#lib/toast.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PostReview from '../approvals/post-review.svelte';
	import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import { refreshSignedOut } from '../channels/reconnect.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import FilterMenu from '../kit/filter-menu.svelte';
	import LoadMore from '../kit/load-more.svelte';
	import type { PickOption } from '../kit/options.ts';
	import CheckMenu from '../kit/check-menu.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import SelectionBar from '../kit/selection-bar.svelte';
	import { queuePausesQueryOptions } from '../shell.ts';
	import { tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import { tagIndex, tagsFor } from '../tags/tags.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import { loadWholeQueue, refreshPublishViews } from './api.ts';
	import { renditionChannel } from './channel-name.ts';
	import { followGoingOut, tellFailed } from './follow-going-out.svelte.ts';
	import { createOpenPost } from './open-post.svelte.ts';
	import OwnDatesDialog from './own-dates-dialog.svelte';
	import PostActions from './post-actions.svelte';
	import PostCommandDialogs from './post-command-dialogs.svelte';
	import { PostCommands } from './post-commands.svelte.ts';
	import { finishMatchingSelection } from './matching-selection.ts';
	import { createPostDates } from './post-dates.ts';
	import PostDestinationActions from './post-destination-actions.svelte';
	import PostDrawer from './post-drawer.svelte';
	import PostGridCard from './post-grid-card.svelte';
	import { createPostLists } from './post-lists.svelte.ts';
	import { numbersByRendition, sumNumbers } from './post-numbers.ts';
	import { postRow } from './post-row.ts';
	import { isDraft } from './post-status.ts';
	import { madeWith, postFilterGroups } from './post-filters.ts';
	import PostTable from './post-table.svelte';
	import { postName, shortName } from './post-title.ts';
	import {
		oldestFirst,
		platformsOf,
		postLayout,
		sortDate,
		sortPosts,
		type PostSort
	} from './post-views.ts';
	import { createPostsFilter } from './posts-filter.svelte.ts';
	import PublishCalendar from './publish-calendar.svelte';
	import PublishViewSwitch from './publish-view-switch.svelte';
	import { dayInZone, type Publication, type Rendition } from './queue.ts';
	import { viewTimeZone, viewZoneKey } from './time-zone.ts';
	import { getPlatformName } from '#lib/utils.ts';

	let { view = 'list' }: { view?: 'list' | 'calendar' } = $props();

	const link = followLinkWorkspace();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	// An approver limited to reviews may read the posts shown to them and nothing
	// else of the workspace: no accounts, tags, numbers or groups.
	const confined = $derived(isConfinedApprover(workspace));
	const openWorkspaceId = $derived(confined ? '' : workspaceId);

	// The page can show another time zone on this device; posts keep the workspace's.
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const workspaceZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');
	const zoneKey = $derived(viewZoneKey(workspaceId));
	let zoneChoice = $derived(readLocalStorage(zoneKey));
	const timeZone = $derived(viewTimeZone(zoneChoice, workspaceZone));
	const dates = $derived(createPostDates(timeZone));
	function chooseZone(zone: string) {
		if (zone === workspaceZone) localStorage.removeItem(zoneKey);
		else localStorage.setItem(zoneKey, zone);
		zoneChoice = zone === workspaceZone ? null : zone;
	}
	let now = $state(new Date());
	const clock = setInterval(() => (now = new Date()), 60_000);
	onDestroy(() => clearInterval(clock));

	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: openWorkspaceId !== ''
	}));
	const accounts = $derived(accountsQuery.data ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const accountName = (rendition: Rendition) =>
		renditionChannel(rendition, accountByID.get(rendition.social_account_id)).name;
	const standing = createChannelStanding(() => openWorkspaceId);
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: openWorkspaceId !== '' && canEdit
	}));
	const pauses = createQuery(() => queuePausesQueryOptions(openWorkspaceId));
	const paused = $derived(new Set((pauses.data ?? []).map((pause) => pause.social_account_id)));
	const tagsQuery = createQuery(() => tagsQueryOptions(openWorkspaceId));
	const tagAssignments = createQuery(() => tagAssignmentsQueryOptions(openWorkspaceId));
	const tags = $derived(tagsQuery.data ?? []);
	const postTags = $derived(tagIndex(tagAssignments.data).posts);
	const tagsOf = (post: Publication) => tagsFor(postTags.get(post.id), tags);

	const lists = createPostLists(() => workspaceId);
	const filter = createPostsFilter(() => ({
		workspaceId,
		accounts,
		groups: groupsQuery.data ?? [],
		tagsOf: (id) => postTags.get(id),
		timeZone,
		weekStartsOn: workspaceCtx.weekStartsOn,
		dated: view === 'list'
	}));

	// Sent posts come page by page. Until the last page is read, what is older
	// than the pages so far waits, so nothing is listed out of its order.
	const step = 40;
	const pagesAtMost = 25;
	let wanted = $state(step);
	let choosingScope = $state<string | null>(null);
	const choosingAll = $derived(choosingScope !== null);
	// Opening a post's details leaves the list as it is.
	const narrowedBy = $derived.by(() => {
		const params = new URLSearchParams(page.url.search);
		params.delete('open');
		return params.toString();
	});
	const selectionScope = $derived(
		JSON.stringify([
			workspaceId,
			narrowedBy,
			filter.search,
			view,
			timeZone,
			workspaceCtx.weekStartsOn,
			canEdit
		])
	);
	// Drafts are on a list of their own, so for them no sent posts have to be read.
	const draftsOnly = $derived(filter.statuses.length === 1 && filter.statuses[0] === 'draft');
	const selectionProgress = $derived(lists.selectionProgress(pagesAtMost, draftsOnly));
	$effect(() => {
		void selectionScope;
		wanted = step;
		choosingScope = null;
		selected = [];
	});
	const found = $derived(
		sortPosts(
			lists.all.filter((post) => filter.matches(post, now)),
			filter.sort
		)
	);
	const listed = $derived(
		lists.completeSince && !draftsOnly && !oldestFirst(filter.sort)
			? found.filter((post) => sortDate(post, filter.sort) >= lists.completeSince)
			: found
	);
	const moreSent = $derived(lists.more && !draftsOnly);
	const moreToRead = $derived(moreSent && lists.pagesRead < pagesAtMost);
	const readingOn = $derived(
		view === 'list' && moreToRead && (oldestFirst(filter.sort) || listed.length < wanted)
	);
	$effect(() => {
		if (readingOn && !lists.loadingMore) lists.loadMore();
	});
	const rows = $derived(listed.map((post) => postRow(post, { accountByID, paused })));
	const undated = $derived(
		lists.all.filter(
			(post) =>
				post.status === 'draft' &&
				!post.scheduled_at &&
				filter.matchesPost(post) &&
				(!filter.accounts || (post.renditions ?? []).some(filter.shows))
		)
	);

	// The grid or the table, as the address says or as last used in this workspace.
	const layoutKey = $derived(`postmovo.publish.layout.${workspaceId}`);
	const layout = $derived(postLayout(page.url, readLocalStorage(layoutKey)));

	// The posts' numbers, read from the oldest sent one on the page to today.
	const numbersFrom = $derived(
		listed
			.filter((post) => post.renditions?.some((item) => item.status === 'published'))
			.map((post) => dayInZone(sortDate(post, 'newest'), timeZone))
			.sort()[0] ?? ''
	);
	const numbersQuery = createInfiniteQuery(() => ({
		...analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			days: 0,
			from: numbersFrom,
			to: dayInZone(new Date(), timeZone),
			accountId: '',
			sort: 'newest',
			limit: 100
		}),
		enabled: openWorkspaceId !== '' && view === 'list' && numbersFrom !== '' && !readingOn
	}));
	$effect(() => loadWholeQueue(numbersQuery));
	const numbers = $derived(numbersByRendition(numbersQuery.data?.pages ?? []));
	const numbersOf = (post: Publication) =>
		sumNumbers(
			(post.renditions ?? []).map((rendition) => rendition.id),
			numbers
		);

	// The details follow the post in the lists, so they show a change made from
	// them. One that is on none of them is read by its ID.
	const openPosts = createOpenPost(() => ({
		workspaceId,
		ready: link.arrived && workspaceId !== '',
		listed: lists.all
	}));
	const opened = $derived(openPosts.publication);
	const openedRow = $derived(opened && postRow(opened, { accountByID, paused }));
	const openPost = (post: Publication) => openPosts.show(post);
	/** A draft is there to be written on; anything else is looked at first. */
	function openListed(post: Publication) {
		if (isDraft(post) && commands.editable(post)) void commands.edit(post);
		else openPost(post);
	}
	const openedIndex = $derived(
		view === 'list' ? listed.findIndex((post) => post.id === openPosts.id) : -1
	);
	function neighbour(offset: number) {
		const post = openedIndex < 0 ? undefined : listed[openedIndex + offset];
		return post && (() => openPost(post));
	}
	const commands = new PostCommands(() => ({
		canEdit,
		account: (rendition) => accountByID.get(rendition.social_account_id),
		accountName,
		open: openPost,
		close: async (id) => {
			if (openPosts.id === id) await openPosts.close();
		},
		refresh: openPosts.refresh,
		review: (post) =>
			reviewable.has(post.id) ? () => (toReview = { workspaceId, postId: post.id }) : undefined
	}));

	// Posts that wait for this person's approval open it from here too.
	const reviews = createQuery(() => ({
		...publicationReviewInboxQueryOptions(publicationReviewQueryAPI, workspaceId),
		enabled:
			workspaceId !== '' &&
			workspace?.can_approve === true &&
			(opened ? [...lists.all, opened] : lists.all).some((post) => post.review_state === 'pending')
	}));
	const reviewable = $derived(
		new Set((reviews.data?.items ?? []).map((review) => review.publication_id))
	);
	let toReview = $state.raw<{ workspaceId: string; postId: string }>();

	followGoingOut(
		() => lists.moving,
		(post, failed) => {
			refreshPublishViews(post.workspace_id);
			openPosts.refresh(post);
			refreshSignedOut(post.workspace_id, post.renditions ?? []);
			if (failed && openPosts.id !== post.id) tellFailed(post, () => openPost(post));
		}
	);

	let selected = $state<string[]>([]);
	const chosenIds = $derived(new Set(selected));
	const chosen = $derived(listed.filter((post) => chosenIds.has(post.id)));
	function choose(id: string, on: boolean) {
		selected = on ? [...selected, id] : selected.filter((other) => other !== id);
	}
	// First the posts on the page, then all that match, once the older ones are read.
	function chooseAll() {
		if (chosen.length < listed.length) {
			selected = listed.map((post) => post.id);
			return;
		}
		wanted = Infinity;
		choosingScope = selectionScope;
	}
	$effect(() => {
		if (choosingScope === null) return;
		const outcome = finishMatchingSelection(choosingScope, selectionScope, selectionProgress);
		if (outcome === 'pending') return;
		choosingScope = null;
		if (outcome === 'obsolete') return;
		wanted = listed.length;
		if (outcome === 'complete') selected = listed.map((post) => post.id);
		else showToast(m.postmovo_posts_select_matching_incomplete(), 'error');
	});
	function clearChosen() {
		if (choosingAll) wanted = listed.length;
		choosingScope = null;
		selected = [];
	}

	// Older links name a post as ?publication=<id>: they go to its own page. So
	// does one in a workspace this person cannot open here.
	const ownPage = $derived.by(() => {
		const { searchParams } = page.url;
		const id = searchParams.get('publication');
		if (id) return { id, home: searchParams.get('workspace_id') };
		if (!openPosts.id || link.arrived || link.pending) return null;
		return { id: openPosts.id, home: searchParams.get('workspace_id') };
	});
	$effect(() => {
		if (!ownPage) return;
		const query = ownPage.home ? `?${new URLSearchParams({ workspace_id: ownPage.home })}` : '';
		void goto(resolveAppPath(`/publications/${encodeURIComponent(ownPage.id)}${query}`), {
			replace: true
		});
	});
	// A whole ID in the search names one post, which may be on none of the lists.
	$effect(() => {
		const id = filter.search.trim();
		if (!/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id)) return;
		untrack(() => {
			filter.search = '';
			openPosts.showID(id);
		});
	});

	// Nothing can be planned without an account, so until there is a post the
	// page is about connecting the first one.
	const newcomer = $derived(standing.none && lists.all.length === 0);
	const loading = $derived(
		Boolean(workspaceId) &&
			((!confined && accountsQuery.isPending) || (view === 'list' && lists.pending))
	);
	const readonlyFrame = $derived(standing.unknown || newcomer);
	const filterGroups = $derived(
		postFilterGroups({
			filter,
			posts: lists.all,
			accounts,
			groups: groupsQuery.data ?? [],
			tags,
			dated: view === 'list'
		})
	);
	const platforms = $derived(platformsOf(accounts));
	let ownDatesOpen = $state(false);
	const sorts = [
		{ value: 'newest', label: m.postmovo_posts_sort_date() },
		{ value: 'oldest', label: m.postmovo_posts_sort_date_oldest() },
		{ value: 'created', label: m.postmovo_posts_sort_created() },
		{ value: 'created-oldest', label: m.postmovo_posts_sort_created_oldest() }
	] satisfies PickOption<PostSort>[];

	function newPost() {
		if (ui.startNewPost()) void goto(resolveAppPath('/'));
	}
	function newPostLink(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}
</script>

<svelte:head>
	<title>{m.common_posts()} - PostMovo</title>
</svelte:head>

<PageContainer title={m.common_all_posts()} themeIconRole="calendar" {loading} loadingLayout="list">
	{#snippet navigation()}
		{#if (chosen.length || choosingAll) && view === 'list'}
			<SelectionBar count={chosen.length} onclear={clearChosen}>
				{#snippet more()}
					{#if choosingAll || chosen.length < listed.length || selectionProgress !== 'complete'}
						<Button variant="outline" disabled={choosingAll} onclick={chooseAll}>
							{#if choosingAll}<Spinner />{/if}{choosingAll || chosen.length === listed.length
								? m.postmovo_posts_select_matching()
								: m.common_select_all()}
						</Button>
					{/if}
				{/snippet}
				<Button
					variant="outline"
					class="text-destructive"
					disabled={choosingAll}
					onclick={() => commands.deleteMany(chosen)}
				>
					<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
				</Button>
			</SelectionBar>
		{:else if !readonlyFrame}
			<Toolbar.Root data-testid="publish-toolbar">
				<Toolbar.Fill>
					<ListSearch
						label={m.postmovo_posts_search()}
						clearLabel={m.posts_clear_search()}
						bind:value={filter.search}
						onclear={() => (filter.search = '')}
					/>
				</Toolbar.Fill>
				<FilterMenu
					groups={filterGroups}
					more={view === 'list'
						? {
								label: m.postmovo_posts_own_dates_ellipsis(),
								on: filter.range.includes('..'),
								run: () => (ownDatesOpen = true),
								clear: () => filter.set({ when: '' })
							}
						: undefined}
					testId="publish-filter"
				/>
				{#if !confined && filter.active}<SaveViewButton />{/if}
				{#if platforms.length > 1}
					<CheckMenu
						label={m.calendar_platform_filter()}
						all={m.postmovo_posts_all_platforms()}
						options={platforms.map((id) => ({
							value: id,
							label: getPlatformName(id),
							platform: id
						}))}
						chosen={filter.platforms}
						onchange={(platform) => filter.set({ platform })}
						testId="publish-platform"
					/>
				{/if}
				<!-- The calendar is always in the order of time. -->
				{#if view === 'list'}
					<PickMenu
						label={m.common_sort_by()}
						prefix={m.postmovo_posts_sort_by()}
						value={filter.sort}
						options={sorts}
						onpick={filter.setSort}
						testId="publish-sort"
					/>
				{/if}
				<PublishViewSwitch
					view={view === 'calendar' ? 'calendar' : layout}
					{layoutKey}
					calendar={!confined}
				/>
				{#if canEdit}
					<Button onclick={newPost} data-testid="posts-new">
						<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
					</Button>
				{/if}
			</Toolbar.Root>
		{/if}
	{/snippet}

	{#if lists.failed && view === 'list'}
		<InlineNotice tone="error" message={m.activity_failed_posts()}>
			{#snippet actions()}
				<Button variant="outline" onclick={() => lists.refetch()}>{m.common_refresh()}</Button>
			{/snippet}
		</InlineNotice>
	{/if}
	{#if newcomer}
		<FirstChannel text={m.postmovo_first_channel_publish()} />
	{:else if view === 'calendar'}
		<PublishCalendar
			{workspaceId}
			{timeZone}
			{workspaceZone}
			weekStartsOn={workspaceCtx.weekStartsOn}
			{filter}
			{canEdit}
			{accountByID}
			{dates}
			{undated}
			{commands}
			onzone={chooseZone}
			onnew={newPostLink}
			onopen={openListed}
		/>
	{:else if rows.length}
		<div data-slot="page-stack">
			{#if layout === 'grid'}
				<CardGrid.Root data-testid="posts-grid">
					{#each rows as row (row.publication.id)}
						{@const post = row.publication}
						<PostGridCard
							{row}
							when={dates.moment(sortDate(post, 'newest'))}
							note={madeWith(post)}
							tags={tagsOf(post)}
							numbers={numbersOf(post)}
							step={commands.next(post)}
							busy={commands.busy !== ''}
							onopen={() => openListed(post)}
							selected={chosenIds.has(post.id)}
							onselect={canEdit ? (on) => choose(post.id, on) : undefined}
						>
							{#snippet menu()}
								<ObjectActionsMenu
									label={m.publication_menu_actions_for({
										title: shortName(postName(post) || m.common_untitled_post())
									})}
									entries={commands.menu(post)}
								/>
							{/snippet}
						</PostGridCard>
					{/each}
				</CardGrid.Root>
			{:else}
				<PostTable
					{rows}
					{numbersOf}
					formatDay={dates.day}
					formatTime={dates.time}
					selectable={canEdit}
					bind:selected
					{commands}
					onopen={openListed}
				/>
			{/if}
			<LoadMore
				more={moreSent && !readingOn}
				loading={lists.loadingMore}
				onmore={() => {
					wanted = listed.length + step;
					lists.loadMore();
				}}
			/>
		</div>
	{:else if readingOn}
		<p class="py-10 text-center text-muted-foreground" role="status">{m.common_loading()}</p>
	{:else if filter.active}
		<EmptyState
			themeIconRole="search"
			title={m.postmovo_posts_none_match()}
			actionLabel={m.common_clear_filters()}
			onAction={() => filter.clear()}
		/>
	{:else}
		<EmptyState
			themeIconRole="calendar"
			title={m.postmovo_posts_empty()}
			actionLabel={canEdit ? m.common_create_post() : undefined}
			onAction={canEdit ? newPost : undefined}
		/>
	{/if}
</PageContainer>

<PostDrawer
	bind:open={() => openPosts.open, (open) => !open && void openPosts.close()}
	row={openedRow}
	missing={openPosts.missing}
	onretry={openPosts.retry}
	workspaceId={openWorkspaceId}
	{accountByID}
	formatDateTime={dates.moment}
	tags={openedRow ? tagsOf(openedRow.publication) : []}
	{numbers}
	canRefresh={canEdit}
	previous={neighbour(-1)}
	next={neighbour(1)}
>
	{#snippet destination(publication, rendition)}
		<PostDestinationActions
			{publication}
			{rendition}
			account={accountByID.get(rendition.social_account_id)}
			{commands}
			{canEdit}
			formatDateTime={dates.moment}
		/>
	{/snippet}
	{#snippet footer(publication)}<PostActions {publication} {commands} {canEdit} />{/snippet}
</PostDrawer>
{#if toReview?.workspaceId === workspaceId}
	{#key workspaceId}
		<PostReview {workspaceId} target={toReview} {accounts} {dates} />
	{/key}
{/if}
{#if ownDatesOpen}
	<OwnDatesDialog
		bind:open={ownDatesOpen}
		range={filter.range}
		{timeZone}
		onapply={(when) => filter.set({ when })}
	/>
{/if}
<PostCommandDialogs
	{commands}
	{workspaceId}
	{timeZone}
	{tags}
	tagIds={postTags.get(commands.taggingId) ?? []}
	{accountName}
	formatDateTime={dates.moment}
	onreconnect={workspace?.can_connect
		? (id) => {
				const account = accountByID.get(id);
				if (account) connectDialog.reconnect(account);
				else connectDialog.show();
			}
		: undefined}
/>
