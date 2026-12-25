<script lang="ts">
	// The Inbox: the posts people commented on, or the mentions of our accounts,
	// and beside the list the one that is open, answered in place.
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import { engagementQueryOptions, workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { inboxQueryAPI } from '#lib/query/inbox.ts';
	import { formatShortActivityTime } from '#lib/relative-time.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformKey, getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { dotted } from '#lib/i18n.ts';
	import XRepliesNotice from '../billing/x-replies-notice.svelte';
	import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import FilterMenu from '../kit/filter-menu.svelte';
	import LoadMore from '../kit/load-more.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import SplitList from '../kit/split-list.svelte';
	import SplitLoading from '../kit/split-loading.svelte';
	import SplitRow from '../kit/split-row.svelte';
	import SplitView from '../kit/split-view.svelte';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import { platformsOf } from '../publish/post-views.ts';
	import { savedRepliesQueryOptions } from '../replies/api.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import CommentCard from './comment-card.svelte';
	import { createCommentChanges, type CommentChange } from './comment-changes.svelte.ts';
	import CommunityPostThumb from './community-post-thumb.svelte';
	import {
		channelsToReconnect,
		groupByPost,
		isUnanswered,
		mentionsAlone,
		preparedReply,
		shownThreads,
		sortGroups,
		type EngagementItem,
		type PostGroup,
		type PostSort,
		type Thread,
		type ThreadShown
	} from './community.ts';
	import { createInboxFilter, type Shown } from './inbox-filter.svelte.ts';
	import ReplyBox from './reply-box.svelte';
	import { createReplying } from './replying.svelte.ts';

	let { kind }: { kind: 'comment' | 'mention' } = $props();
	const comments = $derived(kind === 'comment');

	followLinkWorkspace();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const actorId = $derived($auth.user?.id ?? '');

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: workspaceId !== '' && canEdit
	}));
	const channelGroups = $derived(groupsQuery.data ?? []);
	const filter = createInboxFilter(() => ({ accounts, groups: channelGroups }));
	// Networks and groups are read as their channels, so those come first.
	const choicesKnown = $derived(
		(!filter.platforms.length || accountsQuery.isSuccess) &&
			(!filter.groups.length || groupsQuery.isSuccess)
	);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const nameOf = (accountId: string) => {
		const account = accountByID.get(accountId);
		return account ? socialAccountName(account) : '';
	};

	const pageSize = 100;
	const listQuery = createInfiniteQuery(() => ({
		...engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			accountIds: filter.accountIds,
			unreadOnly: filter.shown === '',
			answeredOnly: filter.shown === 'answered',
			oldestFirst: filter.sort === 'oldest',
			limit: pageSize
		}),
		enabled: Boolean(workspaceId && choicesKnown)
	}));
	const changes = createCommentChanges(() => ({ actorId, workspaceId }));
	const itemsOf = (pages: { items?: (EngagementItem | null)[] | null }[] | undefined) =>
		(pages ?? [])
			.flatMap((part) => (part.items ?? []).flatMap((item) => (item ? changes.shown(item) : [])))
			.filter((item) => !item.deleted_at);
	const items = $derived(itemsOf(listQuery.data?.pages));
	const grouped = $derived(comments ? groupByPost : mentionsAlone);
	const groups = $derived(sortGroups(grouped(items), filter.sort));
	const unreadable = $derived(
		comments ? channelsToReconnect(listQuery.data?.pages[0]?.sync_states ?? []) : []
	);

	// An open post shows every comment on it, answered ones too. A link can open
	// one whose comments are older than the listed ones.
	const listed = $derived(groups.find((group) => group.key === filter.open));
	const publicationId = $derived(comments ? listed?.publicationId || filter.openPublication : '');
	const threadQuery = createInfiniteQuery(() => ({
		...engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			publicationId,
			includeOwn: true,
			limit: pageSize
		}),
		enabled: Boolean(workspaceId && filter.open && publicationId)
	}));
	const current = $derived(
		filter.open
			? (groupByPost(itemsOf(threadQuery.data?.pages)).find((group) => group.key === filter.open) ??
					listed)
			: undefined
	);
	const threadLoading = $derived(
		Boolean(
			filter.open && !current && (listQuery.isPending || (publicationId && threadQuery.isPending))
		)
	);
	const everyone = (thread: Thread<EngagementItem>) => [thread.comment, ...thread.replies];
	const total = $derived(
		(current?.threads ?? []).flatMap(everyone).filter((item) => !item.is_ours).length
	);
	let threadShown = $state<ThreadShown>('');
	const threads = $derived(shownThreads(current?.threads ?? [], threadShown));

	const replying = createReplying(() => ({ actorId, workspaceId }));
	const savedReplies = createQuery(() => savedRepliesQueryOptions(canEdit ? workspaceId : ''));
	// The box opens by itself under the first comment that waits.
	const firstWaiting = $derived(
		current?.threads
			.flatMap(everyone)
			.find((item) => isUnanswered(item) && item.can_reply && !preparedReply(item))?.id ?? ''
	);
	const replyOpen = $derived(replying.writingFor || (replying.closed ? '' : firstWaiting));
	// A new comment goes on the post any of its comments is on.
	const onPost = $derived(
		canEdit
			? (current?.threads ?? []).flatMap(everyone).find((item) => item.can_comment_on_post)
			: undefined
	);
	const postKey = $derived(`post:${filter.open}`);
	function open(group: PostGroup<EngagementItem>) {
		if (group.key === filter.open) return;
		replying.clear();
		threadShown = '';
		// With its publication it stays open when its last comment is answered and
		// it leaves the list.
		filter.show(group.key, comments ? group.publicationId : '');
	}

	const commentCount = (count: number) =>
		count === 1 ? m.engagement_one_comment() : m.engagement_comment_count({ count });
	function detailOf(group: PostGroup<EngagementItem>): string {
		const parts = comments
			? [
					nameOf(group.accountId),
					commentCount(group.threads.reduce((sum, { replies }) => sum + 1 + replies.length, 0))
				]
			: [authorOf(group), nameOf(group.accountId)];
		return dotted([...parts, formatShortActivityTime(group.latestAt)]);
	}
	const authorOf = (group: PostGroup<EngagementItem>) => {
		const mention = group.threads[0]?.comment;
		return mention?.author_name || mention?.author_handle || '';
	};
	const titleOf = (group: PostGroup<EngagementItem>) =>
		(comments ? group.title : group.threads[0]?.comment.body) || nameOf(group.accountId);

	const shownOptions: PickOption<Shown>[] = [
		{ value: '', label: m.postmovo_community_unanswered() },
		{ value: 'all', label: m.common_all() },
		{ value: 'answered', label: m.postmovo_community_answered() }
	];
	const sortOptions: PickOption<PostSort>[] = [
		{ value: 'recent', label: m.postmovo_inbox_newest() },
		{ value: 'oldest', label: m.postmovo_inbox_oldest() },
		{ value: 'unanswered', label: m.postmovo_community_sort_unanswered() }
	];
	const threadOptions: PickOption<ThreadShown>[] = [
		{ value: '', label: m.common_all() },
		{ value: 'waiting', label: m.postmovo_community_unanswered() },
		{ value: 'replied', label: m.postmovo_analytics_replied() }
	];
	const platforms = $derived(
		platformsOf(accounts.map((account) => ({ platform: getPlatformKey(account.platform) })))
	);
	const filterGroups = $derived<FilterGroup[]>([
		{
			id: 'platform',
			label: m.calendar_platform_filter(),
			options:
				platforms.length > 1
					? platforms.map((id) => ({ value: id, label: getPlatformName(id), platform: id }))
					: [],
			chosen: filter.platforms,
			onchange: (platform) => filter.set({ platform })
		},
		{
			id: 'group',
			label: m.postmovo_connections_groups(),
			options: channelGroups.map((group) => ({ value: group.id, label: group.name })),
			chosen: filter.groups,
			onchange: (groups) => filter.set({ groups })
		},
		{
			id: 'account',
			label: m.postmovo_sidebar_channels(),
			options: accounts.map((account) => ({
				value: account.id,
				label: socialAccountName(account),
				platform: account.platform
			})),
			chosen: filter.channels,
			onchange: (channel) => filter.set({ channel })
		}
	]);

	// What can't be taken back is asked first. YouTube never shows a comment
	// again that was hidden there.
	let asked = $state.raw<{ item: EngagementItem; kind: 'hide' | 'delete' } | null>(null);
	let askOpen = $state(false);
	function change(item: EngagementItem, kind: CommentChange) {
		if (kind === 'delete' || (kind === 'hide' && getPlatformKey(item.platform) === 'youtube')) {
			asked = { item, kind };
			askOpen = true;
		} else void changes.make(item, kind);
	}
	function confirmAsked() {
		if (asked) void changes.make(asked.item, asked.kind);
		return { ok: true as const };
	}

	// Comments come from an account, so without one the page is about connecting it.
	const standing = createChannelStanding(() => workspaceId);
	const newcomer = $derived(standing.none && listQuery.isSuccess && items.length === 0);
	const loading = $derived(
		!workspaceId || standing.unknown || accountsQuery.isPending || listQuery.isPending
	);
</script>

{#snippet toolbar()}
	<PickMenu
		label={m.postmovo_community_show()}
		value={filter.shown}
		options={shownOptions}
		onpick={(show) => filter.set({ show })}
		align="start"
		testId="inbox-show"
	/>
	<span class="flex-1"></span>
	{#if filter.active}<SaveViewButton />{/if}
	{#if canEdit && items.some(isUnanswered)}
		<Button
			variant="outline"
			size="icon"
			disabled={replying.busy}
			aria-label={m.postmovo_community_answer_all()}
			title={m.postmovo_community_answer_all()}
			onclick={() => void replying.answerAll(kind, filter.accountIds)}
			data-testid="community-answer-all"
		>
			<ThemeIcon role="check" class="size-4" />
		</Button>
	{/if}
	<FilterMenu groups={filterGroups} testId="inbox-filter" />
{/snippet}

{#snippet order()}
	<PickMenu
		label={m.common_sort_by()}
		value={filter.sort}
		options={sortOptions}
		onpick={(sort) => filter.set({ sort: sort === 'recent' ? '' : sort })}
		testId="inbox-sort"
	/>
{/snippet}

{#snippet list()}
	{#each unreadable as { accountId, platform } (accountId)}
		<div data-slot="pane-part">
			<InlineNotice
				tone="warning"
				message={m.postmovo_community_reconnect({
					channel: nameOf(accountId) || getPlatformName(platform)
				})}
			>
				{#snippet actions()}
					<Button
						variant="outline"
						href={resolveAppPath(`/connections?account_id=${encodeURIComponent(accountId)}`)}
						>{m.video_editor_gate_reconnect_cta()}</Button
					>
				{/snippet}
			</InlineNotice>
		</div>
	{/each}
	{#if comments}
		<div data-slot="pane-part"><XRepliesNotice {workspaceId} /></div>
	{/if}
	{#if loading}
		<SplitLoading />
	{:else if listQuery.isError && !listQuery.data}
		<EmptyState
			variant="muted"
			themeIconRole="communications"
			title={toUserMessage(listQuery.error, m.engagement_load_failed())}
			actionLabel={m.common_retry()}
			onAction={() => void listQuery.refetch()}
		/>
	{:else if groups.length === 0}
		<EmptyState
			variant="muted"
			themeIconRole="communications"
			title={filter.shown === ''
				? m.common_you_re_all_caught_up()
				: comments
					? m.engagement_comments_empty_title()
					: m.postmovo_inbox_no_mentions()}
			description={comments ? m.postmovo_community_empty_body() : m.postmovo_inbox_mentions_hint()}
			testid="inbox-empty"
		/>
	{:else}
		<SplitList testId="inbox-list">
			{#each groups as group (group.key)}
				{@const account = accountByID.get(group.accountId)}
				{@const mention = group.threads[0]?.comment}
				<SplitRow
					title={titleOf(group)}
					detail={detailOf(group)}
					count={comments ? group.unanswered : 0}
					countLabel={m.postmovo_home_unanswered({ count: group.unanswered })}
					open={group.key === filter.open}
					onopen={() => open(group)}
					testId="inbox-row"
				>
					{#snippet lead()}
						{#if comments}
							<CommunityPostThumb
								{workspaceId}
								publicationId={group.publicationId}
								name={nameOf(group.accountId)}
								platform={group.platform}
								avatarUrl={account?.account_avatar_url}
							/>
						{:else}
							<SocialAccountAvatar
								name={authorOf(group)}
								platform={group.platform}
								avatarUrl={mention?.author_avatar_url}
							/>
						{/if}
					{/snippet}
				</SplitRow>
			{/each}
		</SplitList>
		<LoadMore
			more={listQuery.hasNextPage}
			loading={listQuery.isFetchingNextPage}
			onmore={() => void listQuery.fetchNextPage()}
		/>
	{/if}
{/snippet}

{#snippet actions()}
	{#if comments && (current?.threads.length ?? 0) > 1}
		<PickMenu
			label={m.postmovo_community_show()}
			value={threadShown}
			options={threadOptions}
			onpick={(shown) => (threadShown = shown)}
			testId="inbox-thread-show"
		/>
	{/if}
	{#if current?.url}
		<Button variant="outline" href={current.url} target="_blank" rel="noopener noreferrer">
			<ThemeIcon role="external-link" class="size-4" />
			{m.publication_view_on_platform({ platform: getPlatformName(current.platform) })}
		</Button>
	{/if}
	{#if current?.publicationId}
		<Button
			variant="outline"
			href={resolveAppPath(`/publications/${encodeURIComponent(current.publicationId)}`)}
			>{m.publication_detail_title()}</Button
		>
	{/if}
{/snippet}

<PageContainer
	title={comments ? m.common_comments() : m.common_mentions()}
	themeIconRole="communications"
	contentLayout={newcomer ? 'document' : 'split'}
>
	{#if newcomer}
		<FirstChannel text={m.postmovo_first_channel_community()} />
	{:else}
		<SplitView
			title={comments ? m.common_posts() : m.common_mentions()}
			{toolbar}
			tools={order}
			{list}
			heading={comments ? m.common_comments() : m.postmovo_inbox_mention()}
			{actions}
			testId="postmovo-community"
		>
			{#if current}
				{@const account = accountByID.get(current.accountId)}
				{#if comments}
					<div data-slot="pane-part" class="flex items-start gap-3" data-testid="inbox-post">
						<CommunityPostThumb
							{workspaceId}
							publicationId={current.publicationId}
							name={nameOf(current.accountId)}
							platform={current.platform}
							avatarUrl={account?.account_avatar_url}
							class="size-16"
						/>
						<div class="min-w-0 flex-1">
							<p class="font-medium">{nameOf(current.accountId)}</p>
							<p dir="auto" class="line-clamp-3">{current.title}</p>
							<p class="text-muted-foreground">
								{dotted([
									commentCount(total),
									current.unanswered > 0 &&
										m.postmovo_home_unanswered({ count: current.unanswered })
								])}
							</p>
						</div>
						{#if onPost && replying.writingFor !== postKey}
							<Button
								variant="outline"
								onclick={() => void replying.startOnPost(postKey)}
								data-testid="inbox-comment-on-post">{m.postmovo_comment_write()}</Button
							>
						{/if}
					</div>
					{#if onPost && replying.writingFor === postKey}
						<div data-slot="pane-part">
							<ReplyBox
								key={postKey}
								heading={m.postmovo_comment_new({ platform: getPlatformName(current.platform) })}
								placeholder={m.postmovo_comment_placeholder()}
								sendLabel={m.postmovo_comment_send()}
								{replying}
								saved={savedReplies.data ?? []}
								onsend={() => void replying.sendOnPost(postKey, onPost)}
							/>
						</div>
					{/if}
				{/if}
				{#each threads as thread (thread.comment.id)}
					<CommentCard
						item={thread.comment}
						replies={thread.replies}
						onPost={comments ? '' : current.title}
						{canEdit}
						{replying}
						openId={replyOpen}
						saved={savedReplies.data ?? []}
						onchange={change}
					/>
				{/each}
				{#if threads.length === 0 && !threadQuery.hasNextPage}
					<EmptyState
						variant="muted"
						themeIconRole="communications"
						title={m.postmovo_inbox_no_match()}
						actionLabel={m.common_clear_filters()}
						onAction={() => (threadShown = '')}
					/>
				{/if}
				<LoadMore
					more={threadQuery.hasNextPage}
					loading={threadQuery.isFetchingNextPage}
					onmore={() => void threadQuery.fetchNextPage()}
				/>
			{:else if threadLoading}
				<SplitLoading rows={2} />
			{:else if threadQuery.isError}
				<EmptyState
					variant="muted"
					themeIconRole="communications"
					title={toUserMessage(threadQuery.error, m.engagement_load_failed())}
				/>
			{:else}
				<EmptyState
					variant="muted"
					themeIconRole="communications"
					title={comments ? m.postmovo_inbox_no_post_open() : m.postmovo_inbox_no_mention_open()}
					description={m.postmovo_inbox_pick()}
				/>
			{/if}
		</SplitView>
	{/if}
</PageContainer>

<DestructiveConfirmDialog
	bind:open={askOpen}
	title={asked?.kind === 'hide' ? m.common_hide() : m.postmovo_comment_delete()}
	description={asked?.kind === 'hide'
		? m.postmovo_comment_hide_for_good()
		: m.postmovo_comment_delete_hint({ platform: getPlatformName(asked?.item.platform ?? '') })}
	confirmLabel={asked?.kind === 'hide' ? m.common_hide() : m.common_delete()}
	onConfirm={confirmAsked}
/>
