<script lang="ts">
	// One comment with its replies and, once asked for, the box to answer it.
	// Marking it answered takes it off the list without a reply.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { dotted } from '#lib/i18n.ts';
	import CommentWords from './comment-words.svelte';
	import {
		commentUrl,
		isUnanswered,
		itemTime,
		preparedReply,
		type EngagementItem
	} from './community.ts';
	import PreparedReply from './prepared-reply.svelte';
	import ReplyBox from './reply-box.svelte';
	import type { Replying } from './replying.svelte.ts';

	let {
		item,
		replies = [],
		onPost = '',
		canEdit,
		replying,
		replyOpen,
		saved,
		onhide
	}: {
		item: EngagementItem;
		replies?: readonly EngagementItem[];
		/** The post it is on, where that is not shown above it. */
		onPost?: string;
		canEdit: boolean;
		replying: Replying;
		replyOpen: boolean;
		saved: readonly { id: string; title: string; body: string }[];
		onhide: () => void;
	} = $props();

	const unanswered = $derived(isUnanswered(item));
	const link = $derived(commentUrl(item));
	const platform = $derived(getPlatformName(item.platform));
	const answerable = $derived(canEdit && !item.is_ours);
	const sent = $derived(replying.sentTo(item));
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
		size="icon"
		aria-label={label}
		title={label}
		disabled={replying.busy}
		{onclick}><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}
{#snippet answer(author: string, at: string | undefined, text: string, testId?: string)}
	<li data-testid={testId}>
		<span class="text-muted-foreground">{dotted([author, at && formatActivityTime(at)])}</span>
		<CommentWords {text} platform={item.platform} />
	</li>
{/snippet}

<article data-slot="pane-part" class="group flex items-start gap-3" data-testid="community-comment">
	<SocialAccountAvatar
		name={item.author_name || item.author_handle || ''}
		platform={item.platform}
		avatarUrl={item.author_avatar_url}
		size="sm"
	/>
	<div class="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)] gap-2">
		<div class="flex min-h-8 items-center gap-2">
			<div class="min-w-0 flex-1">
				<p class="flex flex-wrap items-center gap-x-2">
					<span class="font-medium">{item.author_name || item.author_handle}</span>
					<span class="text-muted-foreground">{formatActivityTime(itemTime(item))}</span>
				</p>
				{#if onPost}
					<p class="truncate text-muted-foreground">
						{m.postmovo_community_on_post({ post: onPost })}
					</p>
				{/if}
			</div>
			<div
				class="flex items-center opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100"
			>
				{#if link}
					<Button
						variant="ghost"
						size="icon"
						href={link}
						target="_blank"
						rel="noopener noreferrer"
						aria-label={m.publication_view_on_platform({ platform })}
						title={m.publication_view_on_platform({ platform })}
						><ThemeIcon role="external-link" class="size-4" /></Button
					>
					{@render action('copy', m.common_copy_link(), () => void copyLink())}
				{/if}
				{#if answerable && item.can_hide}
					{@render action('eye-off', m.common_hide(), onhide)}
				{/if}
			</div>
			{#if answerable && item.can_reply && !replyOpen}
				<Button variant="outline" disabled={replying.busy} onclick={() => void replying.start(item)}
					>{m.engagement_reply()}</Button
				>
			{/if}
			{#if answerable}
				<Button
					variant={unanswered ? 'outline' : 'secondary'}
					size="icon"
					aria-pressed={!unanswered}
					aria-label={m.postmovo_community_mark_answered()}
					title={unanswered ? m.postmovo_community_mark_answered() : m.engagement_mark_unread()}
					disabled={replying.busy}
					onclick={() => void replying.toggleAnswered(item)}
					data-testid="community-answered"
					><ThemeIcon
						role="check"
						class={['size-4', !unanswered && 'text-success-foreground']}
					/></Button
				>
			{/if}
		</div>
		<CommentWords text={item.body} platform={item.platform} />
		{#if replies.length > 0 || item.reply_body || sending}
			<ul class="grid gap-2 border-s-2 ps-3">
				{#each replies as reply (reply.id)}
					{@render answer(
						reply.is_ours
							? m.postmovo_community_you_replied()
							: reply.author_name || reply.author_handle,
						itemTime(reply),
						reply.body
					)}
				{/each}
				{#if item.reply_body}
					{@render answer(
						m.postmovo_community_you_replied(),
						item.replied_at,
						item.reply_body,
						'community-own-reply'
					)}
				{/if}
				{#if sending}
					{@render answer(m.postmovo_community_you_replied(), undefined, sending)}
				{/if}
			</ul>
		{/if}
		{#if answerable && item.can_reply && replyOpen}
			<ReplyBox {item} {replying} {saved} />
		{:else if canEdit && preparedReply(item)}
			<PreparedReply {item} {replying} />
		{/if}
	</div>
</article>
