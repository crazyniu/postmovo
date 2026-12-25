<script lang="ts">
	// One comment with the answers under it.
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { dotted } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import type { ComponentProps } from 'svelte';
	import CommentItem from './comment-item.svelte';
	import CommentWords from './comment-words.svelte';
	import type { EngagementItem } from './community.ts';

	let {
		item,
		replies = [],
		onPost = '',
		...rest
	}: Omit<ComponentProps<typeof CommentItem>, 'nested' | 'note' | 'children'> & {
		replies?: readonly EngagementItem[];
		/** The post it is on, where that is not shown above it. */
		onPost?: string;
	} = $props();

	// Our own answer stands among the others once the network has listed it.
	// Until then, and for old ones, only its words are known.
	const own = $derived(replies.filter((reply) => reply.is_ours));
	const known = $derived(own.length === 0 ? item.reply_body : '');
	const sent = $derived(rest.replying.sentTo(item));
	const sending = $derived(
		sent && sent !== item.reply_body && !own.some((reply) => reply.body === sent) ? sent : ''
	);
</script>

{#snippet answer(text: string, at?: string, testId?: string)}
	<li data-testid={testId}>
		<span class="text-muted-foreground"
			>{dotted([m.postmovo_community_you_replied(), at && formatActivityTime(at)])}</span
		>
		<CommentWords {text} platform={item.platform} />
	</li>
{/snippet}

<article data-slot="pane-part" class="flex items-start gap-3" data-testid="community-comment">
	<SocialAccountAvatar
		name={item.author_name || item.author_handle || ''}
		platform={item.platform}
		avatarUrl={item.author_avatar_url}
		size="sm"
	/>
	<div class="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)] gap-2">
		<CommentItem
			{item}
			note={onPost ? m.postmovo_community_on_post({ post: onPost }) : ''}
			{...rest}
		>
			{#if replies.length > 0 || known || sending}
				<ul class="grid gap-2 border-s-2 ps-3">
					{#each replies as reply (reply.id)}
						<li class="grid grid-cols-[minmax(0,1fr)] gap-2" data-testid="community-answer">
							<CommentItem item={reply} nested {...rest} />
						</li>
					{/each}
					{#if known}{@render answer(known, item.replied_at, 'community-own-reply')}{/if}
					{#if sending}{@render answer(sending)}{/if}
				</ul>
			{/if}
		</CommentItem>
	</div>
</article>
