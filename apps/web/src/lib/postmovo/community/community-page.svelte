<script lang="ts">
	import { tick } from 'svelte';
	// PostMovo fork: Buffer's Community. Comments sit under the post they are
	// on (or in one list), and each can be answered, hidden or marked answered
	// without leaving the page. Upstream's Inbox stays for admins.
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import { SvelteMap } from 'svelte/reactivity';
	import { engagementQueryOptions, workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import PageTabs from '#lib/components/page-tabs.svelte';
	import Segmented from '../segmented.svelte';

	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { isSubmitShortcut } from '#lib/shortcuts.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { inboxQueryAPI } from '#lib/query/inbox.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { createChannelStanding } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import XRepliesNotice from '#lib/postmovo/billing/x-replies-notice.svelte';
	import FirstChannel from '#lib/postmovo/channels/first-channel.svelte';
	import CommentScoreRing from '#lib/postmovo/scorecard/comment-score-ring.svelte';
	import { savedRepliesQueryOptions } from '../replies/api.ts';
	import { commentAction, discardPreparedReply, markAllAnswered, markAnswered } from './actions.ts';
	import CommentCard from './comment-card.svelte';
	import CommunityPostThumb from './community-post-thumb.svelte';
	import PostStrip from './post-strip.svelte';
	import {
		channelProblems,
		communityViewFromURL,
		groupByPost,
		isUnanswered,
		preparedReply,
		type CommunityView,
		type EngagementItem
	} from './community.ts';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const actorId = $derived($auth.user?.id ?? '');

	const view = $derived<CommunityView>(communityViewFromURL(page.url));
	const kind = $derived(page.url.searchParams.get('tab') === 'mentions' ? 'mention' : 'comment');
	const channel = $derived(page.url.searchParams.get('channel') ?? '');
	// Unanswered (default), all, or answered only.
	const show = $derived(page.url.searchParams.get('show') ?? '');
	const showAll = $derived(show === 'all' || show === 'answered');

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));

	const listQuery = createInfiniteQuery(() =>
		engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			accountId: channel,
			unreadOnly: !showAll,
			answeredOnly: show === 'answered',
			limit: 100
		})
	);
	// Each tab shows what still waits for an answer, whatever the filters say.
	const waitingQuery = (waiting: 'comment' | 'mention') =>
		createInfiniteQuery(() =>
			engagementQueryOptions(inboxQueryAPI, workspaceId, {
				kind: waiting,
				accountId: '',
				unreadOnly: true,
				limit: 1
			})
		);
	const commentsWaiting = waitingQuery('comment');
	const mentionsWaiting = waitingQuery('mention');
	const waiting = $derived({
		comments: commentsWaiting.data?.pages[0]?.total ?? 0,
		mentions: mentionsWaiting.data?.pages[0]?.total ?? 0
	});
	function pageItems(pages: { items?: (EngagementItem | null)[] | null }[] | undefined) {
		return (pages ?? []).flatMap((result) =>
			(result.items ?? []).flatMap((item) => (item ? [item] : []))
		);
	}
	const items = $derived(pageItems(listQuery.data?.pages));
	const groups = $derived(groupByPost(items));
	const problems = $derived(channelProblems(listQuery.data?.pages[0]?.sync_states ?? []));

	// `post` opens one post's comments, as Insights links them. `publication`
	// finds that post when its comments are older than the ones listed.
	let chosenKey = $state(page.url.searchParams.get('post') ?? '');
	const linkedPublication = $derived(
		chosenKey && chosenKey === page.url.searchParams.get('post')
			? (page.url.searchParams.get('publication') ?? '')
			: ''
	);
	const listed = $derived(groups.find((group) => group.key === chosenKey));
	const linked = $derived(!listed && Boolean(linkedPublication));
	const threadPublication = $derived(
		linked ? linkedPublication : ((listed ?? groups[0])?.publicationId ?? '')
	);
	// The open post shows every comment on it, answered ones too.
	const threadQuery = createInfiniteQuery(() => ({
		...engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			publicationId: threadPublication,
			limit: 100
		}),
		enabled: Boolean(workspaceId && threadPublication && view === 'post')
	}));
	const threadGroups = $derived(groupByPost(pageItems(threadQuery.data?.pages)));
	const linkedGroup = $derived(
		linked ? threadGroups.find((group) => group.key === chosenKey) : undefined
	);
	const selected = $derived(linked ? linkedGroup : (listed ?? groups[0]));
	const selectedFull = $derived(
		threadGroups.find((group) => group.key === selected?.key) ?? selected
	);
	const strip = $derived(linkedGroup ? [linkedGroup, ...groups] : groups);

	const tabs = $derived([
		{
			id: 'comments',
			label: m.common_comments(),
			href: pathWith('tab', ''),
			count: waiting.comments
		},
		{
			id: 'mentions',
			label: m.common_mentions(),
			href: pathWith('tab', 'mentions'),
			count: waiting.mentions
		}
	]);
	// An empty tab points at the other one when something waits there.
	const elsewhere = $derived(tabs.find((tab) => tab.id !== activeTab && tab.count > 0));
	const activeTab = $derived(kind === 'mention' ? 'mentions' : 'comments');
	const channelOptions = $derived([
		{ value: '', label: m.postmovo_publish_all_channels() },
		...accounts.map((account) => ({ value: account.id, label: destinationAccountLabel(account) }))
	]);
	const showOptions = [
		{ value: '', label: m.postmovo_community_unanswered() },
		{ value: 'all', label: m.common_all() },
		{ value: 'answered', label: m.postmovo_community_answered() }
	];

	const viewOptions: { id: CommunityView; icon: ThemeIconRole; label: () => string }[] = [
		{ id: 'post', icon: 'layout', label: m.postmovo_community_by_post },
		{ id: 'list', icon: 'publications', label: m.common_list }
	];

	function pathWith(key: string, value: string) {
		const url = new URL(page.url.href);
		if (value) url.searchParams.set(key, value);
		else url.searchParams.delete(key);
		return `/community${url.search}`;
	}
	function hrefWith(key: string, value: string) {
		return resolveAppPath(pathWith(key, value));
	}
	function setParam(key: string, value: string) {
		void goto(hrefWith(key, value), { replace: true, reset: false });
	}

	function accountName(id: string) {
		const account = accountByID.get(id);
		return account ? destinationAccountLabel(account) : '';
	}
	function settingsHref(accountId: string) {
		return resolveAppPath(`/connections?account_id=${encodeURIComponent(accountId)}`);
	}

	// Replying: one open reply box, and replies sent here shown until the next sync.
	let replyTo = $state('');
	let draft = $state('');
	let replyField = $state<HTMLTextAreaElement | null>(null);
	const savedReplies = createQuery(() => savedRepliesQueryOptions(canEdit ? workspaceId : ''));
	// The box opens by itself under the first unanswered comment. Once something
	// is written it belongs to that comment, also when another becomes the first.
	function keepReply(item: EngagementItem) {
		replyTo = item.id;
	}
	// A saved reply fills an empty box, or follows what is already written.
	function insertSaved(item: EngagementItem, text: string) {
		keepReply(item);
		draft = !draft.trim() ? text : `${draft.trimEnd()} ${text}`;
	}
	let busy = $state('');
	const sentReplies = new SvelteMap<string, string>();
	const firstUnanswered = $derived(
		selectedFull?.threads.find(
			({ comment }) => isUnanswered(comment) && comment.can_reply && !preparedReply(comment)
		)?.comment.id ?? ''
	);
	const openReply = $derived(replyTo || (view === 'post' ? firstUnanswered : ''));
	async function startReply(item: EngagementItem) {
		// A reply the network refused, or one an app wrote, is here to start from.
		if (replyTo !== item.id) draft = failedReply(item) || preparedReply(item);
		replyTo = item.id;
		await tick();
		replyField?.focus();
	}

	function failedReply(item: EngagementItem) {
		return isUnanswered(item) && !item.replied_at ? (sentReplies.get(item.id) ?? '') : '';
	}

	async function sendReply(item: EngagementItem, text = draft.trim()) {
		if (!text || busy) return;
		busy = `${item.id}:reply`;
		const result = await commentAction(actorId, workspaceId, item, 'reply', text);
		busy = '';
		if (!result.ok) {
			showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
			return;
		}
		sentReplies.set(item.id, text);
		// What is being written under another comment stays.
		if (replyTo && replyTo !== item.id) return;
		draft = '';
		replyTo = '';
	}
	async function discardPrepared(item: EngagementItem) {
		if (busy) return;
		busy = `${item.id}:discard`;
		const result = await discardPreparedReply(workspaceId, item.id);
		busy = '';
		if (!result.ok) showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
	}
	async function toggleAnswered(item: EngagementItem) {
		if (busy) return;
		busy = `${item.id}:read`;
		const result = await markAnswered(workspaceId, [item.id], isUnanswered(item));
		busy = '';
		if (!result.ok) showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
	}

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
		if (!result.ok)
			return { ok: false, message: toUserMessage(result.error, m.engagement_action_failed()) };
		return {
			ok: true,
			successMessage: m.engagement_hide_queued({ platform: getPlatformName(item.platform) })
		};
	}

	const initialLoading = $derived(
		Boolean(workspaceId) && (accountsQuery.isPending || listQuery.isPending)
	);
	// Comments come from a channel, so without one the page is about connecting
	// it. Filters and views wait until they are known to be of use.
	const standing = createChannelStanding(() => workspaceId);
	const newcomer = $derived(standing.none && waiting.comments + waiting.mentions === 0);
	const frameQuiet = $derived(newcomer || standing.unknown);
	const loadError = $derived(
		listQuery.isError && !listQuery.data
			? toUserMessage(listQuery.error, m.engagement_load_failed())
			: ''
	);

	// Mark all as answered: every unanswered comment the filters cover, undoable.
	const canAnswerAll = $derived(canEdit && items.some(isUnanswered));
	async function answerAll() {
		if (busy) return;
		busy = 'all:read';
		const result = await markAllAnswered(workspaceId, kind, channel);
		busy = '';
		if (!result.ok) {
			showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
			return;
		}
		const { ids } = result;
		showToast(m.postmovo_community_answered_all({ count: ids.length }), 'success', {
			actionLabel: m.common_undo(),
			onAction: () => void markAnswered(workspaceId, ids, false)
		});
	}
	function selectPost(key: string) {
		chosenKey = key;
		replyTo = '';
		draft = '';
	}
</script>

{#snippet replyForm(item: EngagementItem)}
	<form
		class="mt-3 rounded-lg border border-field-border bg-background transition-colors focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/20"
		onsubmit={(event) => {
			event.preventDefault();
			void sendReply(item);
		}}
	>
		<Textarea
			bind:ref={replyField}
			bind:value={draft}
			rows={2}
			placeholder={m.engagement_reply_placeholder()}
			aria-label={m.engagement_reply()}
			class="min-h-16 resize-none border-0 shadow-none focus-visible:ring-0"
			oninput={() => keepReply(item)}
			onkeydown={(event) => {
				if (isSubmitShortcut(event)) {
					event.preventDefault();
					void sendReply(item);
				}
			}}
		/>
		<div class="flex items-center gap-2 px-2 pb-2">
			<div class="flex min-w-0 flex-1 gap-1.5 overflow-x-auto">
				{#each savedReplies.data ?? [] as saved (saved.id)}
					<button
						type="button"
						class="h-7 max-w-48 shrink-0 truncate rounded-full border px-3 text-xs hover:bg-accent hover:text-accent-foreground focus-visible:outline-2 focus-visible:outline-ring [@media(pointer:coarse)]:h-9"
						aria-label={m.postmovo_replies_insert({ title: saved.title })}
						title={saved.body}
						onclick={() => insertSaved(item, saved.body)}>{saved.title}</button
					>
				{/each}
			</div>
			<Button
				type="submit"
				variant="focal"
				size="sm"
				disabled={!draft.trim() || Boolean(busy)}
				aria-label={m.engagement_send_reply()}
			>
				<ThemeIcon role="send" class="size-4" />
				<span class="max-sm:sr-only">{m.engagement_reply()}</span>
			</Button>
		</div>
	</form>
{/snippet}

{#snippet card(item: EngagementItem, replies: EngagementItem[], onPost = '')}
	<CommentCard
		{item}
		{replies}
		{onPost}
		sent={isUnanswered(item) ? undefined : sentReplies.get(item.id)}
		{canEdit}
		busy={Boolean(busy)}
		answering={busy === `${item.id}:read`}
		replyOpen={openReply === item.id}
		onreply={() => void startReply(item)}
		onhide={() => askHide(item)}
		ontoggleanswered={() => void toggleAnswered(item)}
		onsendprepared={() => void sendReply(item, preparedReply(item))}
		ondiscardprepared={() => void discardPrepared(item)}
	>
		{#snippet replyBox()}
			{@render replyForm(item)}
		{/snippet}
	</CommentCard>
{/snippet}

{#snippet titleTools()}
	<SaveViewButton />
	{#if kind === 'comment'}
		<CommentScoreRing unanswered={waiting.comments} />
	{/if}
{/snippet}

{#snippet headerActions()}
	<Segmented
		value={view}
		options={viewOptions.map((option) => ({
			value: option.id,
			label: option.label(),
			icon: option.icon,
			href: hrefWith('view', option.id === 'list' ? 'list' : '')
		}))}
		label={m.postmovo_community_view()}
		optionLabels="wide"
	/>
{/snippet}

<PageContainer
	title={m.common_inbox()}
	themeIconRole="communications"
	headerActionLayout="inline"
	loading={initialLoading}
	loadingLayout="list"
	trailing={frameQuiet ? undefined : titleTools}
	actions={frameQuiet ? undefined : headerActions}
>
	{#snippet navigation()}
		{#if !frameQuiet}
			<div class="flex flex-col gap-3">
				<PageTabs active={activeTab} label={m.common_inbox()} {tabs} />
				<div class="flex flex-wrap items-center gap-2">
					<AppSelect
						value={channel}
						options={channelOptions}
						ariaLabel={m.postmovo_sidebar_channels()}
						class="min-w-0 flex-1 basis-36 sm:w-56 sm:flex-none sm:basis-auto"
						onValueChange={(value) => setParam('channel', value)}
					/>
					<AppSelect
						value={show}
						options={showOptions}
						ariaLabel={m.postmovo_community_show()}
						class="min-w-0 flex-1 basis-36 sm:w-44 sm:flex-none sm:basis-auto"
						onValueChange={(value) => setParam('show', value)}
					/>
					{#if canAnswerAll}
						<Button
							variant="ghost"
							size="sm"
							class="ms-auto [@media(pointer:coarse)]:min-h-11"
							disabled={Boolean(busy)}
							onclick={() => void answerAll()}
							data-testid="community-answer-all"
						>
							<ThemeIcon role="check" class="size-4" />
							{m.postmovo_community_answer_all()}
						</Button>
					{/if}
				</div>
			</div>
		{/if}
	{/snippet}

	{#if newcomer}
		<FirstChannel text={m.postmovo_first_channel_community()} />
	{:else}
		{@render conversations()}
	{/if}
</PageContainer>

{#snippet conversations()}
	<div class="flex flex-col gap-4" data-testid="postmovo-community">
		{#each problems as problem (problem.accountId)}
			{@const name = accountName(problem.accountId) || getPlatformName(problem.platform)}
			<InlineNotice
				tone="warning"
				message={problem.problem === 'reconnect'
					? m.postmovo_community_reconnect({ channel: name })
					: m.postmovo_community_off({ channel: name })}
			>
				{#snippet actions()}
					<Button variant="focal" size="sm" href={settingsHref(problem.accountId)}>
						{problem.problem === 'reconnect'
							? m.video_editor_gate_reconnect_cta()
							: m.account_imports_turn_on()}
					</Button>
				{/snippet}
			</InlineNotice>
		{/each}
		<XRepliesNotice {workspaceId} />

		{#if loadError}
			<EmptyState
				themeIconRole="communications"
				title={loadError}
				actionLabel={m.common_refresh()}
				onAction={() => void listQuery.refetch()}
			/>
		{:else if groups.length === 0 && !linked}
			<EmptyState
				themeIconRole="communications"
				title={showAll ? m.engagement_comments_empty_title() : m.common_you_re_all_caught_up()}
				description={m.postmovo_community_empty_body()}
				actionLabel={elsewhere
					? m.postmovo_community_open_tab({ tab: elsewhere.label, count: elsewhere.count })
					: undefined}
				actionHref={elsewhere ? resolveAppPath(elsewhere.href) : undefined}
			/>
		{:else if view === 'list'}
			<div class="flex flex-col gap-3">
				{#each items.filter((item) => !item.is_ours) as item (item.id)}
					{@render card(
						item,
						[],
						item.publication_title?.trim() || item.publication_excerpt?.trim() || ''
					)}
				{/each}
			</div>
		{:else}
			<div class="flex flex-col gap-4 md:flex-row md:items-start">
				<PostStrip
					{workspaceId}
					groups={strip}
					selectedKey={selected?.key ?? ''}
					{accountByID}
					onselect={selectPost}
				/>

				{#if selectedFull}
					{@const account = accountByID.get(selectedFull.accountId)}
					{@const total = selectedFull.threads.reduce(
						(sum, thread) => sum + 1 + thread.replies.length,
						0
					)}
					<section class="flex min-w-0 flex-1 flex-col gap-3" aria-label={selectedFull.title}>
						<div class="flex flex-wrap items-start gap-3 rounded-xl border bg-card p-4">
							<CommunityPostThumb
								{workspaceId}
								publicationId={selectedFull.publicationId}
								name={account ? destinationAccountLabel(account) : ''}
								platform={selectedFull.platform}
								avatarUrl={account?.account_avatar_url}
								class="size-16"
							/>
							<div class="min-w-0 flex-1">
								<p class="text-xs text-muted-foreground">{accountName(selectedFull.accountId)}</p>
								<p class="line-clamp-3 text-sm">{selectedFull.title}</p>
								<p class="mt-1 text-xs text-muted-foreground">
									{total === 1
										? m.engagement_one_comment()
										: m.engagement_comment_count({ count: total })}
									{#if selectedFull.unanswered > 0}
										· <span class="font-medium text-foreground"
											>{m.postmovo_home_unanswered({ count: selectedFull.unanswered })}</span
										>
									{/if}
								</p>
							</div>
							{#if selectedFull.url || selectedFull.publicationId}
								<div class="flex flex-wrap gap-2 max-sm:w-full">
									{#if selectedFull.url}
										<Button
											variant="outline"
											size="sm"
											href={selectedFull.url}
											target="_blank"
											rel="noopener noreferrer"
										>
											<ThemeIcon role="external-link" class="size-4" />
											{m.publication_view_on_platform({
												platform: getPlatformName(selectedFull.platform)
											})}
										</Button>
									{/if}
									{#if selectedFull.publicationId}
										<Button
											variant="outline"
											size="sm"
											href={resolveAppPath(
												`/publications/${encodeURIComponent(selectedFull.publicationId)}`
											)}
										>
											{m.publication_detail_title()}
										</Button>
									{/if}
								</div>
							{/if}
						</div>
						{#each selectedFull.threads as thread (thread.comment.id)}
							{@render card(thread.comment, thread.replies)}
						{/each}
						{#if threadQuery.hasNextPage}
							<div class="flex justify-center">
								<Button
									variant="outline"
									disabled={threadQuery.isFetchingNextPage}
									onclick={() => void threadQuery.fetchNextPage()}>{m.common_load_more()}</Button
								>
							</div>
						{/if}
					</section>
				{:else if threadQuery.isPending}
					<p class="flex-1 text-sm text-muted-foreground" role="status">{m.common_loading()}</p>
				{:else}
					<div class="min-w-0 flex-1">
						<EmptyState
							themeIconRole="communications"
							title={threadQuery.isError
								? toUserMessage(threadQuery.error, m.engagement_load_failed())
								: m.engagement_comments_empty_title()}
							description={threadQuery.isError ? undefined : m.postmovo_community_empty_body()}
						/>
					</div>
				{/if}
			</div>
		{/if}

		{#if listQuery.hasNextPage}
			<div class="flex justify-center">
				<Button
					variant="outline"
					disabled={listQuery.isFetchingNextPage}
					onclick={() => void listQuery.fetchNextPage()}>{m.common_load_more()}</Button
				>
			</div>
		{/if}
	</div>
{/snippet}

<DestructiveConfirmDialog
	bind:open={hideOpen}
	title={m.common_hide()}
	description={m.engagement_hide_confirm_description()}
	confirmLabel={m.common_hide()}
	onConfirm={confirmHide}
/>
