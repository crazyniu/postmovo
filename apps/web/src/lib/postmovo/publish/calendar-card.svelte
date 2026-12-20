<script lang="ts">
	// PostMovo fork: one post on the Publish calendar, as Buffer's card: the
	// channel, time, state and tag colours on top, the title in two lines and
	// the video frame.
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import PostThumbnail from './post-thumbnail.svelte';
	import { renditionTitle, type CalendarPost } from './calendar.ts';
	import { offNetwork } from './network-deletion.ts';
	import { postText, postVideo } from './queue.ts';
	import { tagHex, type Tag } from '../tags/tags.ts';

	let {
		item,
		channel,
		channelName,
		time,
		tags = [],
		compact = false,
		dragging = false,
		busy = false,
		...rest
	}: {
		item: CalendarPost;
		channel?: SocialAccount;
		channelName: string;
		time: string;
		tags?: readonly Pick<Tag, 'id' | 'name' | 'color'>[];
		compact?: boolean;
		dragging?: boolean;
		busy?: boolean;
	} & HTMLButtonAttributes = $props();

	const title = $derived(
		renditionTitle(item.rendition) ||
			postText(item.publication, item.rendition) ||
			m.common_untitled_post()
	);
	const video = $derived(Boolean(postVideo(item.publication)));
	// Deleted from its network (#108): the card stays on its day, greyed.
	const gone = $derived(item.status === 'published' && offNetwork(item.rendition));
	const thumbClass = $derived(
		[
			'col-start-2 row-span-2 row-start-1 shrink-0 rounded-md',
			compact ? 'h-7 w-5' : 'h-10 w-7'
		].join(' ')
	);
	const statusLabel = $derived(
		item.status === 'published'
			? m.activity_tab_published()
			: item.status === 'failed'
				? m.activity_tab_failed()
				: item.status === 'draft'
					? m.activity_status_draft()
					: m.postmovo_publish_queue()
	);
</script>

<button
	type="button"
	{...rest}
	aria-busy={busy}
	class={[
		'grid w-full min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-2 rounded-lg border bg-card text-start text-card-foreground shadow-xs transition-shadow hover:shadow-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
		compact ? 'px-1.5 py-1' : 'gap-y-0.5 px-2 py-1.5',
		item.status === 'published' && 'bg-muted/40',
		item.status === 'failed' && 'border-destructive/50 bg-destructive/5',
		item.status === 'draft' && 'border-dashed shadow-none',
		rest.draggable && 'cursor-grab active:cursor-grabbing',
		(dragging || busy) && 'opacity-40',
		gone && 'text-muted-foreground shadow-none'
	]}
	data-testid="calendar-post"
	data-status={item.status}
	data-off-network={gone || undefined}
>
	<span class="flex min-w-0 items-center gap-1.5 overflow-hidden text-xs whitespace-nowrap">
		<SocialAccountAvatar
			name={channelName}
			platform={item.rendition.platform}
			avatarUrl={channel?.account_avatar_url}
			size="sm"
			class="size-4 shrink-0"
		/>
		<span class={['shrink-0 font-semibold tabular-nums', gone && 'line-through']}>{time}</span>
		{#if gone}
			<ThemeIcon role="delete" class="size-3.5 shrink-0" />
		{:else if item.status === 'published'}
			<ProtectedIcon icon="success" class="size-3.5 shrink-0 text-success-foreground" />
		{:else if item.status === 'failed'}
			<ProtectedIcon icon="warning" class="size-3.5 shrink-0 text-destructive" />
		{/if}
		{#if tags.length}
			<span class="ms-auto flex shrink-0 items-center -space-x-0.5" aria-hidden="true">
				{#each tags.slice(0, 3) as tag (tag.id)}
					<i
						class="size-2 rounded-full ring-1 ring-card"
						style:background={tagHex(tag.color)}
						title={tag.name}
					></i>
				{/each}
			</span>
		{/if}
		<span class="sr-only"
			>{statusLabel}, {channelName}{#if tags.length}, {tags
					.map((tag) => tag.name)
					.join(', ')}{/if}</span
		>
	</span>
	<span
		dir="auto"
		class={[
			'col-start-1 min-w-0 text-xs break-words',
			gone ? 'text-muted-foreground' : 'text-foreground',
			compact ? 'truncate text-muted-foreground' : 'line-clamp-2 leading-snug'
		]}>{title}</span
	>
	<PostThumbnail
		publication={item.publication}
		class={[thumbClass, gone && 'opacity-60 grayscale'].filter(Boolean).join(' ')}
	>
		{#snippet fallback()}
			{#if video}
				<span class="{thumbClass} border bg-foreground/70"></span>
			{/if}
		{/snippet}
	</PostThumbnail>
	{#if video && !compact}
		<span
			class="pointer-events-none col-start-2 row-span-2 row-start-1 grid place-items-center text-white drop-shadow"
			aria-hidden="true"><ProtectedIcon icon="play" class="size-3 fill-current" /></span
		>
	{/if}
</button>
