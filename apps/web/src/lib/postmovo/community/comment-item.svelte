<script lang="ts">
	// One comment, or an answer under it, with what can be done with it: like,
	// hide, delete, answer. Marking it answered takes it off the list without a
	// reply.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import CommentWords from './comment-words.svelte';
	import type { CommentChange } from './comment-changes.svelte.ts';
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
		nested = false,
		note = '',
		canEdit,
		replying,
		openId,
		saved,
		onchange,
		children
	}: {
		item: EngagementItem;
		/** It stands under the comment it answers. */
		nested?: boolean;
		/** A quiet line under the author. */
		note?: string;
		canEdit: boolean;
		replying: Replying;
		/** The comment whose reply box is open. */
		openId: string;
		saved: readonly { id: string; title: string; body: string }[];
		onchange: (item: EngagementItem, change: CommentChange) => void;
		/** Between the comment and its reply box. */
		children?: Snippet;
	} = $props();

	const unanswered = $derived(isUnanswered(item));
	const link = $derived(commentUrl(item));
	const platform = $derived(getPlatformName(item.platform));
	const author = $derived(item.author_name || item.author_handle);
	const answerable = $derived(canEdit && !item.is_ours);
	const replyOpen = $derived(openId === item.id);
	const likes = $derived(item.like_count ?? 0);
	const canReact = $derived(canEdit && (item.liked ? item.can_unlike : item.can_like));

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
	<Button variant="ghost" size="icon" aria-label={label} title={label} {onclick}
		><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}
{#snippet heart()}
	<ThemeIcon role="favorite" class={['size-4', item.liked && 'fill-current text-destructive']} />
	{#if likes > 0}<span class="tabular-nums">{likes}</span>{/if}
{/snippet}

<div class="group grid grid-cols-[minmax(0,1fr)] gap-2">
	<div class="flex min-h-8 items-center gap-2">
		<div class="min-w-0 flex-1">
			<p class="flex flex-wrap items-center gap-x-2">
				<span class="font-medium"
					>{nested && item.is_ours ? m.postmovo_community_you_replied() : author}</span
				>
				<span class="text-muted-foreground">{formatActivityTime(itemTime(item))}</span>
				{#if item.hidden}
					<Badge variant="secondary" title={m.postmovo_comment_hidden_hint({ platform })}
						>{m.postmovo_comment_hidden()}</Badge
					>
				{/if}
			</p>
			{#if note}<p class="truncate text-muted-foreground">{note}</p>{/if}
		</div>
		<div
			class="flex items-center opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100"
		>
			{#if link && !nested}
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
			{#if canEdit && item.can_delete}
				{@render action('delete', m.common_delete(), () => onchange(item, 'delete'))}
			{/if}
			{#if answerable && item.can_hide && !item.hidden}
				{@render action('eye-off', m.common_hide(), () => onchange(item, 'hide'))}
			{/if}
		</div>
		{#if canReact}
			<Button
				variant="ghost"
				size={likes > 0 ? 'default' : 'icon'}
				aria-pressed={item.liked}
				aria-label={likes > 0 ? `${m.engagement_like()}, ${likes}` : m.engagement_like()}
				title={m.engagement_like()}
				onclick={() => onchange(item, item.liked ? 'unlike' : 'like')}
				data-testid="community-like">{@render heart()}</Button
			>
		{:else if likes > 0}
			<span
				class="flex items-center gap-2 text-muted-foreground"
				title={m.analytics_likes()}
				data-testid="community-likes">{@render heart()}</span
			>
		{/if}
		{#if canEdit && item.can_unhide}
			<Button variant="outline" onclick={() => onchange(item, 'unhide')}
				>{m.postmovo_comment_unhide()}</Button
			>
		{/if}
		{#if answerable && item.can_reply && !replyOpen}
			<Button
				variant={nested ? 'ghost' : 'outline'}
				disabled={replying.busy}
				onclick={() => void replying.start(item)}>{m.engagement_reply()}</Button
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
</div>
{@render children?.()}
{#if answerable && item.can_reply && replyOpen}
	<ReplyBox
		key={item.id}
		heading={m.postmovo_comment_replying_to({ name: author })}
		{replying}
		{saved}
		onsend={() => void replying.send(item)}
	/>
{:else if canEdit && preparedReply(item)}
	<PreparedReply {item} {replying} />
{/if}
