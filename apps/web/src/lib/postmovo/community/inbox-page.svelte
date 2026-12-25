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
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { inboxQueryAPI } from '#lib/query/inbox.ts';
	import { formatShortActivityTime } from '#lib/relative-time.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';
	import ApiButton from '../api/api-button.svelte';
	import XRepliesNotice from '../billing/x-replies-notice.svelte';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import FilterMenu from '../kit/filter-menu.svelte';
	import LoadMore from '../kit/load-more.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import SplitLoading from '../kit/split-loading.svelte';
	import SplitRow from '../kit/split-row.svelte';
	import SplitView from '../kit/split-view.svelte';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import { savedRepliesQueryOptions } from '../replies/api.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import { commentAction } from './actions.ts';
	import CommentCard from './comment-card.svelte';
	import CommunityPostThumb from './community-post-thumb.svelte';
	import {
		channelProblems,
		groupByPost,
		isUnanswered,
		mentionsAlone,
		preparedReply,
		sortGroups,
		type EngagementItem,
		type PostGroup,
		type PostSort
	} from './community.ts';
	import { createInboxFilter, type Shown } from './inbox-filter.svelte.ts';
	import { createReplying } from './replying.svelte.ts';

	let { kind }: { kind: 'comment' | 'mention' } = $props();
	const comments = $derived(kind === 'comment');

	followLinkWorkspace();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const actorId = $derived($auth.user?.id ?? '');
	const filter = createInboxFilter();

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const nameOf = (accountId: string) => {
		const account = accountByID.get(accountId);
		return account ? socialAccountName(account) : '';
	};

	const pageSize = 100;
	const listQuery = createInfiniteQuery(() =>
		engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			accountId: filter.channel,
			unreadOnly: filter.shown === '',
			answeredOnly: filter.shown === 'answered',
			limit: pageSize
		})
	);
	const itemsOf = (pages: { items?: (EngagementItem | null)[] | null }[] | undefined) =>
		(pages ?? []).flatMap((part) => (part.items ?? []).flatMap((item) => item ?? []));
	const items = $derived(itemsOf(listQuery.data?.pages));
	const grouped = $derived(comments ? groupByPost : mentionsAlone);
	const groups = $derived(sortGroups(grouped(items), filter.sort));
	const problems = $derived(
		comments ? channelProblems(listQuery.data?.pages[0]?.sync_states ?? []) : []
	);

	// An open post shows every comment on it, answered ones too. A link can open
	// one whose comments are older than the listed ones.
	const listed = $derived(groups.find((group) => group.key === filter.open));
	const publicationId = $derived(comments ? listed?.publicationId || filter.openPublication : '');
	const threadQuery = createInfiniteQuery(() => ({
		...engagementQueryOptions(inboxQueryAPI, workspaceId, { kind, publicationId, limit: pageSize }),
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
	const total = $derived(
		(current?.threads ?? []).reduce((sum, thread) => sum + 1 + thread.replies.length, 0)
	);

	const replying = createReplying(() => ({ actorId, workspaceId }));
	const savedReplies = createQuery(() => savedRepliesQueryOptions(canEdit ? workspaceId : ''));
	// The box opens by itself under the first comment that waits.
	const firstWaiting = $derived(
		current?.threads.find(
			({ comment }) => isUnanswered(comment) && comment.can_reply && !preparedReply(comment)
		)?.comment.id ?? ''
	);
	const replyOpen = $derived(replying.writingFor || firstWaiting);
	function open(group: PostGroup<EngagementItem>) {
		if (group.key === filter.open) return;
		replying.clear();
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
		return [...parts, formatShortActivityTime(group.latestAt)].filter(Boolean).join(' · ');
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
		{ value: 'unanswered', label: m.postmovo_community_sort_unanswered() }
	];
	const filterGroups = $derived<FilterGroup[]>([
		{
			id: 'account',
			label: m.postmovo_sidebar_channels(),
			options: accounts.map((account) => ({
				value: account.id,
				label: socialAccountName(account),
				platform: account.platform
			})),
			chosen: filter.channel ? [filter.channel] : [],
			single: true,
			onchange: ([channel = '']) => filter.set({ channel })
		}
	]);

	let hideItem = $state.raw<EngagementItem | null>(null);
	let hideOpen = $state(false);
	function askHide(item: EngagementItem) {
		hideItem = item;
		hideOpen = true;
	}
	async function confirmHide(): Promise<DestructiveActionOutcome> {
		const item = hideItem;
		if (!item) return { ok: false };
		const result = await commentAction(actorId, workspaceId, item, 'hide');
		if (!result.ok) {
			return { ok: false, message: toUserMessage(result.error, m.engagement_action_failed()) };
		}
		return {
			ok: true,
			successMessage: m.engagement_hide_queued({ platform: getPlatformName(item.platform) })
		};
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
			onclick={() => void replying.answerAll(kind, filter.channel)}
			data-testid="community-answer-all"
		>
			<ThemeIcon role="check" class="size-4" />
		</Button>
	{/if}
	<FilterMenu groups={filterGroups} testId="inbox-filter" />
	<ApiButton page="inbox" compact />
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
	{#each problems as problem (problem.accountId)}
		{@const channel = nameOf(problem.accountId) || getPlatformName(problem.platform)}
		<div data-slot="pane-part">
			<InlineNotice
				tone="warning"
				message={problem.problem === 'reconnect'
					? m.postmovo_community_reconnect({ channel })
					: m.postmovo_community_off({ channel })}
			>
				{#snippet actions()}
					<Button
						variant="outline"
						href={resolveAppPath(
							`/connections?account_id=${encodeURIComponent(problem.accountId)}`
						)}
						>{problem.problem === 'reconnect'
							? m.video_editor_gate_reconnect_cta()
							: m.account_imports_turn_on()}</Button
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
		<ul data-testid="inbox-list">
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
		</ul>
		<LoadMore
			more={listQuery.hasNextPage}
			loading={listQuery.isFetchingNextPage}
			onmore={() => void listQuery.fetchNextPage()}
		/>
	{/if}
{/snippet}

{#snippet actions()}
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
								{[
									commentCount(total),
									current.unanswered > 0 &&
										m.postmovo_home_unanswered({ count: current.unanswered })
								]
									.filter(Boolean)
									.join(' · ')}
							</p>
						</div>
					</div>
				{/if}
				{#each current.threads as thread (thread.comment.id)}
					<CommentCard
						item={thread.comment}
						replies={thread.replies}
						onPost={comments ? '' : current.title}
						{canEdit}
						{replying}
						replyOpen={replyOpen === thread.comment.id}
						saved={savedReplies.data ?? []}
						onhide={() => askHide(thread.comment)}
					/>
				{/each}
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
	bind:open={hideOpen}
	title={m.common_hide()}
	description={m.engagement_hide_confirm_description()}
	confirmLabel={m.common_hide()}
	onConfirm={confirmHide}
/>
