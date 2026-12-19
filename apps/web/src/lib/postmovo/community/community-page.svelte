<script lang="ts">
	// PostMovo fork: Buffer's Community. Comments sit under the post they are
	// on (or in one list), and each can be answered, hidden or marked answered
	// without leaving the page. Upstream's Inbox stays for admins.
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
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { isSubmitShortcut } from '#lib/inbox-triage.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { inboxQueryAPI } from '#lib/query/inbox.ts';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { savedRepliesQueryOptions } from '../replies/api.ts';
	import { commentAction, markAnswered } from './actions.ts';
	import CommunityPostThumb from './community-post-thumb.svelte';
	import {
		channelProblems,
		communityViewFromURL,
		groupByPost,
		isUnanswered,
		itemTime,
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
	const showAll = $derived(page.url.searchParams.get('show') === 'all');

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));

	const listQuery = createInfiniteQuery(() =>
		engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			accountId: channel,
			unreadOnly: !showAll,
			limit: 100
		})
	);
	function pageItems(pages: { items?: (EngagementItem | null)[] | null }[] | undefined) {
		return (pages ?? []).flatMap((result) =>
			(result.items ?? []).flatMap((item) => (item ? [item] : []))
		);
	}
	const items = $derived(pageItems(listQuery.data?.pages));
	const groups = $derived(groupByPost(items));
	const problems = $derived(channelProblems(listQuery.data?.pages[0]?.sync_states ?? []));

	// `post` opens one post's comments, as Insights' per-post table links them.
	let chosenKey = $state(page.url.searchParams.get('post') ?? '');
	const selected = $derived(groups.find((group) => group.key === chosenKey) ?? groups[0]);
	// The open post shows every comment on it, answered ones too.
	const threadQuery = createInfiniteQuery(() => ({
		...engagementQueryOptions(inboxQueryAPI, workspaceId, {
			kind,
			publicationId: selected?.publicationId ?? '',
			limit: 100
		}),
		enabled: Boolean(workspaceId && selected?.publicationId && view === 'post')
	}));
	const selectedFull = $derived.by(() => {
		if (!selected) return undefined;
		const full = groupByPost(pageItems(threadQuery.data?.pages)).find(
			(group) => group.key === selected.key
		);
		return full ?? selected;
	});

	const tabs = $derived([
		{ id: 'comments', label: m.common_comments(), active: kind === 'comment' },
		{ id: 'mentions', label: m.common_mentions(), active: kind === 'mention' }
	]);
	const channelOptions = $derived([
		{ value: '', label: m.postmovo_publish_all_channels() },
		...accounts.map((account) => ({ value: account.id, label: destinationAccountLabel(account) }))
	]);
	const showOptions = [
		{ value: '', label: m.postmovo_community_unanswered() },
		{ value: 'all', label: m.common_all() }
	];

	const viewOptions: { id: CommunityView; icon: ThemeIconRole; label: () => string }[] = [
		{ id: 'post', icon: 'layout', label: m.postmovo_community_by_post },
		{ id: 'list', icon: 'publications', label: m.common_list }
	];

	function hrefWith(key: string, value: string) {
		const url = new URL(page.url.href);
		if (value) url.searchParams.set(key, value);
		else url.searchParams.delete(key);
		return resolveAppPath(`/community${url.search}`);
	}
	function setParam(key: string, value: string) {
		void goto(hrefWith(key, value), { replace: true, reset: false });
	}

	function accountName(id: string) {
		const account = accountByID.get(id);
		return account ? destinationAccountLabel(account) : '';
	}
	function settingsHref(accountId: string) {
		return resolveAppPath(`/settings?tab=accounts&account_id=${encodeURIComponent(accountId)}`);
	}

	// Replying: one open reply box, and replies sent here shown until the next sync.
	let replyTo = $state('');
	let draft = $state('');
	const savedReplies = createQuery(() => savedRepliesQueryOptions(canEdit ? workspaceId : ''));
	// A saved reply fills an empty box, or follows what is already written.
	function insertSaved(text: string) {
		draft = !draft.trim() ? text : `${draft.trimEnd()} ${text}`;
	}
	let busy = $state('');
	const sentReplies = new SvelteMap<string, string>();
	const firstUnanswered = $derived(
		selectedFull?.threads.find((thread) => isUnanswered(thread.comment) && thread.comment.can_reply)
			?.comment.id ?? ''
	);
	const openReply = $derived(replyTo || (view === 'post' ? firstUnanswered : ''));
	function startReply(item: EngagementItem) {
		if (replyTo !== item.id) draft = '';
		replyTo = item.id;
	}

	async function sendReply(item: EngagementItem) {
		const text = draft.trim();
		if (!text || busy) return;
		busy = `${item.id}:reply`;
		const result = await commentAction(actorId, workspaceId, item, 'reply', text);
		busy = '';
		if (!result.ok) {
			showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
			return;
		}
		sentReplies.set(item.id, text);
		draft = '';
		replyTo = '';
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
	const loadError = $derived(
		listQuery.isError && !listQuery.data
			? toUserMessage(listQuery.error, m.engagement_load_failed())
			: ''
	);
	const totalUnanswered = $derived(groups.reduce((sum, group) => sum + group.unanswered, 0));
</script>

{#snippet iconButton(icon: ThemeIconRole, label: string, onclick: () => void, pending = false)}
	<Button
		variant="ghost"
		size="icon-sm"
		class="size-11 text-muted-foreground md:size-8"
		aria-label={label}
		title={label}
		disabled={pending || Boolean(busy)}
		{onclick}
	>
		<ThemeIcon role={icon} class="size-4" />
	</Button>
{/snippet}

{#snippet replyBox(item: EngagementItem)}
	<form
		class="mt-3 rounded-lg border bg-background focus-within:ring-2 focus-within:ring-ring"
		onsubmit={(event) => {
			event.preventDefault();
			void sendReply(item);
		}}
	>
		<Textarea
			bind:value={draft}
			rows={2}
			placeholder={m.engagement_reply_placeholder()}
			aria-label={m.engagement_reply()}
			class="min-h-16 resize-none border-0 shadow-none focus-visible:ring-0"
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
						onclick={() => insertSaved(saved.body)}>{saved.title}</button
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

{#snippet comment(item: EngagementItem, replies: EngagementItem[], onPost = '')}
	{@const unanswered = isUnanswered(item)}
	{@const sent = sentReplies.get(item.id)}
	<article class="rounded-lg border bg-card p-4" data-testid="community-comment">
		<div class="flex items-start gap-3">
			<SocialAccountAvatar
				name={item.author_name || item.author_handle || ''}
				platform={item.platform}
				avatarUrl={item.author_avatar_url}
				size="sm"
			/>
			<div class="min-w-0 flex-1">
				<div class="flex flex-wrap items-center gap-x-2 text-sm">
					<span class="font-semibold">{item.author_name || item.author_handle}</span>
					<span class="text-muted-foreground">{formatActivityTime(itemTime(item))}</span>
					{#if !unanswered && !item.is_ours}
						<span
							class="inline-flex items-center gap-1 rounded-full bg-muted px-2 text-xs font-medium text-muted-foreground"
						>
							<ThemeIcon
								role="check"
								class="size-3 text-success-foreground"
							/>{m.postmovo_community_answered()}
						</span>
					{/if}
				</div>
				{#if onPost}
					<p class="truncate text-xs text-muted-foreground">
						{m.postmovo_community_on_post({ post: onPost })}
					</p>
				{/if}
				<p class="mt-1 text-sm break-words whitespace-pre-line">{item.body}</p>
			</div>
			{#if canEdit && !item.is_ours}
				<div class="flex shrink-0 items-center">
					{#if item.can_reply && openReply !== item.id}
						{@render iconButton('reply', m.engagement_reply(), () => startReply(item))}
					{/if}
					{#if item.can_hide}
						{@render iconButton('eye-off', m.common_hide(), () => askHide(item))}
					{/if}
					{@render iconButton(
						unanswered ? 'check' : 'undo',
						unanswered ? m.postmovo_community_mark_answered() : m.engagement_mark_unread(),
						() => void toggleAnswered(item),
						busy === `${item.id}:read`
					)}
				</div>
			{/if}
		</div>
		{#if replies.length > 0 || sent}
			<ul class="ms-4 mt-3 flex flex-col gap-2 border-s-2 ps-4">
				{#each replies as reply (reply.id)}
					<li class="text-sm">
						<span class="text-xs text-muted-foreground">
							{reply.is_ours
								? m.postmovo_community_you_replied()
								: reply.author_name || reply.author_handle}
							· {formatActivityTime(itemTime(reply))}
						</span>
						<p class="break-words whitespace-pre-line">{reply.body}</p>
					</li>
				{/each}
				{#if sent}
					<li class="text-sm">
						<span class="text-xs text-muted-foreground">{m.postmovo_community_you_replied()}</span>
						<p class="break-words whitespace-pre-line">{sent}</p>
					</li>
				{/if}
			</ul>
		{/if}
		{#if canEdit && item.can_reply && openReply === item.id}
			{@render replyBox(item)}
		{/if}
	</article>
{/snippet}

<PageContainer
	title={m.postmovo_nav_community()}
	themeIconRole="communications"
	headerActionLayout="inline"
	loading={initialLoading}
	loadingLayout="list"
>
	{#snippet actions()}
		<nav
			aria-label={m.postmovo_community_view()}
			class="inline-flex gap-0.5 rounded-lg border p-0.5"
		>
			{#each viewOptions as option (option.id)}
				<a
					href={hrefWith('view', option.id === 'list' ? 'list' : '')}
					aria-current={view === option.id ? 'page' : undefined}
					class={[
						'inline-flex min-h-9 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11',
						view === option.id
							? 'bg-muted text-foreground'
							: 'text-muted-foreground hover:text-foreground'
					]}
				>
					<ThemeIcon role={option.icon} class="size-4" />
					<span class="max-sm:sr-only">{option.label()}</span>
				</a>
			{/each}
		</nav>
	{/snippet}
	{#snippet navigation()}
		<div class="flex flex-col gap-3">
			<nav aria-label={m.postmovo_nav_community()} class="flex items-center gap-1 border-b">
				{#each tabs as tab (tab.id)}
					<a
						href={hrefWith('tab', tab.id === 'mentions' ? 'mentions' : '')}
						aria-current={tab.active ? 'page' : undefined}
						class={[
							'-mb-px inline-flex min-h-11 items-center gap-1.5 border-b-2 px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
							tab.active
								? 'border-primary text-foreground'
								: 'border-transparent text-muted-foreground hover:text-foreground'
						]}
					>
						{tab.label}
						{#if tab.active && !showAll && totalUnanswered > 0}
							<span class="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums"
								>{totalUnanswered}</span
							>
						{/if}
					</a>
				{/each}
			</nav>
			<div class="flex flex-wrap items-center gap-2">
				<AppSelect
					value={channel}
					options={channelOptions}
					ariaLabel={m.postmovo_sidebar_channels()}
					class="w-full sm:w-56"
					onValueChange={(value) => setParam('channel', value)}
				/>
				<AppSelect
					value={showAll ? 'all' : ''}
					options={showOptions}
					ariaLabel={m.postmovo_community_show()}
					class="w-full sm:w-44"
					onValueChange={(value) => setParam('show', value)}
				/>
			</div>
		</div>
	{/snippet}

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

		{#if loadError}
			<EmptyState
				themeIconRole="communications"
				title={loadError}
				actionLabel={m.common_refresh()}
				onAction={() => void listQuery.refetch()}
			/>
		{:else if groups.length === 0}
			<EmptyState
				themeIconRole="communications"
				title={showAll ? m.engagement_comments_empty_title() : m.common_you_re_all_caught_up()}
				description={m.postmovo_community_empty_body()}
			/>
		{:else if view === 'list'}
			<div class="flex flex-col gap-3">
				{#each items.filter((item) => !item.is_ours) as item (item.id)}
					{@render comment(
						item,
						[],
						item.publication_title?.trim() || item.publication_excerpt?.trim() || ''
					)}
				{/each}
			</div>
		{:else}
			<div class="flex flex-col gap-4 md:flex-row md:items-start">
				<nav
					aria-label={m.common_posts()}
					class="flex gap-2 overflow-x-auto pb-1 md:w-64 md:shrink-0 md:flex-col md:overflow-visible md:pb-0"
				>
					{#each groups as group (group.key)}
						{@const active = group.key === selected?.key}
						{@const account = accountByID.get(group.accountId)}
						<button
							type="button"
							aria-current={active ? 'true' : undefined}
							onclick={() => {
								chosenKey = group.key;
								replyTo = '';
								draft = '';
							}}
							class={[
								'flex w-56 shrink-0 items-center gap-3 rounded-lg border p-2 text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:w-full',
								active ? 'border-primary bg-primary/5' : 'bg-card hover:bg-muted/40'
							]}
						>
							<CommunityPostThumb
								{workspaceId}
								publicationId={group.publicationId}
								name={account ? destinationAccountLabel(account) : ''}
								platform={group.platform}
								avatarUrl={account?.account_avatar_url}
							/>
							<span class="min-w-0 flex-1">
								<span class="line-clamp-2 text-sm"
									>{group.title || accountName(group.accountId)}</span
								>
								<span class="text-xs text-muted-foreground">
									{group.unanswered > 0
										? m.postmovo_home_unanswered({ count: group.unanswered })
										: formatActivityTime(group.latestAt)}
								</span>
							</span>
						</button>
					{/each}
				</nav>

				{#if selectedFull}
					{@const account = accountByID.get(selectedFull.accountId)}
					{@const total = selectedFull.threads.reduce(
						(sum, thread) => sum + 1 + thread.replies.length,
						0
					)}
					<section class="flex min-w-0 flex-1 flex-col gap-3" aria-label={selectedFull.title}>
						<div class="flex items-start gap-3 rounded-lg border bg-card p-4">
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
							{#if selectedFull.url}
								<Button
									variant="ghost"
									size="sm"
									href={selectedFull.url}
									target="_blank"
									rel="noopener noreferrer"
								>
									{m.common_open_post()}
								</Button>
							{/if}
						</div>
						{#each selectedFull.threads as thread (thread.comment.id)}
							{@render comment(thread.comment, thread.replies)}
						{/each}
					</section>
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
</PageContainer>

<DestructiveConfirmDialog
	bind:open={hideOpen}
	title={m.common_hide()}
	description={m.engagement_hide_confirm_description()}
	confirmLabel={m.common_hide()}
	onConfirm={confirmHide}
/>
