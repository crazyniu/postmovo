<script lang="ts">
	// PostMovo fork: one comment in Community with its replies. Open, copy and
	// hide show on hover (always on touch); the round button marks it answered
	// or brings it back, so it never needs a reply to leave the queue.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import CommentWords from './comment-words.svelte';
	import PreparedReply from './prepared-reply.svelte';
	import {
		commentUrl,
		isUnanswered,
		itemTime,
		preparedReply,
		type EngagementItem
	} from './community.ts';

	let {
		item,
		replies = [],
		onPost = '',
		sent,
		canEdit,
		busy,
		answering,
		replyOpen,
		onreply,
		onhide,
		ontoggleanswered,
		onsendprepared,
		ondiscardprepared,
		replyBox
	}: {
		item: EngagementItem;
		replies?: EngagementItem[];
		/** The post it is on, shown in the List view. */
		onPost?: string;
		/** A reply sent from here, shown until the network has taken it. */
		sent?: string;
		canEdit: boolean;
		/** Another action is running: actions wait. */
		busy: boolean;
		/** This comment's answered state is being saved. */
		answering: boolean;
		replyOpen: boolean;
		onreply: () => void;
		onhide: () => void;
		ontoggleanswered: () => void;
		/** Send, or throw away, the answer an app wrote. */
		onsendprepared: () => void;
		ondiscardprepared: () => void;
		replyBox: Snippet;
	} = $props();

	const unanswered = $derived(isUnanswered(item));
	const link = $derived(commentUrl(item));
	const platform = $derived(getPlatformName(item.platform));
	const sending = $derived(sent && sent !== item.reply_body ? sent : '');

	async function copyLink() {
		try {
			await writeClipboardText(link);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_community_copy_failed(), 'error');
		}
	}
</script>

{#snippet action(icon: ThemeIconRole, label: string, onclick: () => void)}
	<Button
		variant="ghost"
		size="icon-sm"
		class="size-11 text-muted-foreground md:size-8"
		aria-label={label}
		title={label}
		disabled={busy}
		{onclick}
	>
		<ThemeIcon role={icon} class="size-4" />
	</Button>
{/snippet}

<article class="group rounded-xl border bg-card p-4" data-testid="community-comment">
	<!-- The text runs under the keys, so they never narrow it on a phone. -->
	<div class="grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3">
		<SocialAccountAvatar
			name={item.author_name || item.author_handle || ''}
			platform={item.platform}
			avatarUrl={item.author_avatar_url}
			size="sm"
		/>
		<div class="min-w-0">
			<div class="flex flex-wrap items-center gap-x-2 text-sm">
				<span class="font-semibold">{item.author_name || item.author_handle}</span>
				<span class="text-muted-foreground">{formatActivityTime(itemTime(item))}</span>
			</div>
			{#if onPost}
				<p class="truncate text-xs text-muted-foreground">
					{m.postmovo_community_on_post({ post: onPost })}
				</p>
			{/if}
		</div>
		<div class="flex shrink-0 items-center gap-0.5">
			<div
				class="flex items-center transition-opacity [@media(hover:hover)]:opacity-0 [@media(hover:hover)]:group-focus-within:opacity-100 [@media(hover:hover)]:group-hover:opacity-100"
			>
				{#if link}
					<Button
						variant="ghost"
						size="icon-sm"
						class="size-11 text-muted-foreground md:size-8"
						href={link}
						target="_blank"
						rel="noopener noreferrer"
						aria-label={m.publication_view_on_platform({ platform })}
						title={m.publication_view_on_platform({ platform })}
					>
						<ThemeIcon role="external-link" class="size-4" />
					</Button>
					{@render action('copy', m.common_copy_link(), () => void copyLink())}
				{/if}
				{#if canEdit && !item.is_ours}
					{#if item.can_hide}
						{@render action('eye-off', m.common_hide(), onhide)}
					{/if}
					{#if item.can_reply && !replyOpen}
						{@render action('reply', m.engagement_reply(), onreply)}
					{/if}
				{/if}
			</div>
			{#if canEdit && !item.is_ours}
				<button
					type="button"
					class={[
						'grid size-11 place-items-center rounded-full border transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-50 md:size-8',
						unanswered
							? 'text-muted-foreground hover:border-success hover:text-success-foreground'
							: 'border-success bg-success text-success-foreground'
					]}
					aria-pressed={!unanswered}
					aria-label={m.postmovo_community_mark_answered()}
					title={unanswered ? m.postmovo_community_mark_answered() : m.engagement_mark_unread()}
					disabled={answering || busy}
					onclick={ontoggleanswered}
					data-testid="community-answered"
				>
					<ThemeIcon role="check" class="size-4" />
				</button>
			{/if}
		</div>
		<div class="col-span-2 col-start-2 text-sm">
			<CommentWords text={item.body} platform={item.platform} />
		</div>
	</div>
	{#if replies.length > 0 || item.reply_body || sending}
		<ul class="ms-4 mt-3 flex flex-col gap-2 border-s-2 ps-4">
			{#each replies as reply (reply.id)}
				<li class="text-sm">
					<span class="text-xs text-muted-foreground">
						{reply.is_ours
							? m.postmovo_community_you_replied()
							: reply.author_name || reply.author_handle}
						· {formatActivityTime(itemTime(reply))}
					</span>
					<CommentWords text={reply.body} platform={item.platform} />
				</li>
			{/each}
			{#if item.reply_body}
				<li class="text-sm" data-testid="community-own-reply">
					<span class="text-xs text-muted-foreground">
						{m.postmovo_community_you_replied()}
						{#if item.replied_at}· {formatActivityTime(item.replied_at)}{/if}
					</span>
					<CommentWords text={item.reply_body} platform={item.platform} />
				</li>
			{/if}
			{#if sending}
				<li class="text-sm">
					<span class="text-xs text-muted-foreground">{m.postmovo_community_you_replied()}</span>
					<CommentWords text={sending} platform={item.platform} />
				</li>
			{/if}
		</ul>
	{/if}
	{#if canEdit && item.can_reply && replyOpen}
		{@render replyBox()}
	{:else if canEdit && preparedReply(item)}
		<PreparedReply
			{item}
			{busy}
			onsend={onsendprepared}
			onedit={onreply}
			ondiscard={ondiscardprepared}
		/>
	{/if}
</article>
