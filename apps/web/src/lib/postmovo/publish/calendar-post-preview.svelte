<script lang="ts">
	// PostMovo fork: what a click on a calendar post shows, as Buffer's preview:
	// the channel and state, the video frame, title and text, the post's numbers
	// once sent, and the actions the page passes in.
	import type { Snippet } from 'svelte';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationPreviewMedia } from '#lib/publication-preview.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import { renditionTitle, type CalendarPost } from './calendar.ts';
	import { postText, postVideo } from './queue.ts';

	export type PostNumbers = { views?: number; likes?: number; comments?: number };

	let {
		item,
		channel,
		channelName,
		when,
		numbers,
		actions
	}: {
		item: CalendarPost;
		channel?: SocialAccount;
		channelName: string;
		when: string;
		numbers?: PostNumbers;
		actions: Snippet;
	} = $props();

	const title = $derived(renditionTitle(item.rendition));
	const text = $derived(postText(item.publication, item.rendition));
	const videoMedia = $derived(postVideo(item.publication));
	const video = $derived(Boolean(videoMedia));
	// A post without a picture or video shows its text across the preview.
	const hasMedia = $derived(video || Boolean(publicationPreviewMedia(item.publication)));
	const duration = $derived.by(() => {
		const seconds = Math.round((videoMedia?.duration_ms ?? 0) / 1000);
		if (seconds <= 0) return '';
		return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
	});
	const count = new Intl.NumberFormat(getLocaleTag(), { notation: 'compact' });
	const stats = $derived(
		numbers
			? [
					{ label: m.analytics_views(), value: numbers.views },
					{ label: m.analytics_likes(), value: numbers.likes },
					{ label: m.common_comments(), value: numbers.comments }
				]
			: []
	);
</script>

<div class="flex flex-col" data-testid="calendar-post-preview">
	<div class="flex items-center gap-2.5 border-b px-4 py-3">
		<SocialAccountAvatar
			name={channelName}
			platform={item.rendition.platform}
			avatarUrl={channel?.account_avatar_url}
			size="sm"
		/>
		<span class="min-w-0 flex-1 truncate text-sm font-semibold">{channelName}</span>
		<span
			class={[
				'inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium',
				item.status === 'published' && 'bg-success/15 text-success-foreground',
				item.status === 'failed' && 'bg-destructive/10 text-destructive',
				(item.status === 'queued' || item.status === 'draft') && 'bg-muted text-muted-foreground'
			]}
		>
			{#if item.status === 'draft'}<span>{m.activity_status_draft()} ·</span>{/if}
			<ProtectedIcon
				icon={item.status === 'published'
					? 'success'
					: item.status === 'failed'
						? 'warning'
						: 'pending'}
				class="size-3.5"
			/>{when}
		</span>
	</div>
	<div class="flex gap-3.5 p-4">
		{#if hasMedia}
			<span class="relative shrink-0">
				<PostThumbnail publication={item.publication} class="block h-36 w-20 rounded-lg">
					{#snippet fallback()}
						<span class="block h-36 w-20 rounded-lg border bg-foreground/70"></span>
					{/snippet}
				</PostThumbnail>
				{#if video}
					<span
						class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
						aria-hidden="true"><ProtectedIcon icon="play" class="size-6 fill-current" /></span
					>
				{/if}
				{#if duration}
					<span
						class="absolute end-1 bottom-1 rounded bg-black/60 px-1 text-[10.5px] text-white tabular-nums"
						>{duration}</span
					>
				{/if}
			</span>
		{/if}
		<div class="min-w-0 flex-1">
			{#if title}
				<p dir="auto" class="mb-1 text-sm leading-snug font-semibold break-words">{title}</p>
			{/if}
			<p
				dir="auto"
				class="line-clamp-5 text-sm leading-relaxed break-words whitespace-pre-line text-muted-foreground"
			>
				{text || m.common_untitled_post()}
			</p>
			{#if item.status === 'failed' && item.rendition.error_message}
				<p class="mt-2 rounded-md bg-destructive/10 px-2 py-1.5 text-xs text-destructive">
					{item.rendition.error_message}
				</p>
			{/if}
		</div>
	</div>
	{#if stats.length}
		<dl class="grid grid-cols-3 border-t">
			{#each stats as stat (stat.label)}
				<div class="px-4 py-2.5">
					<dt class="text-xs text-muted-foreground">{stat.label}</dt>
					<dd class="text-base font-semibold tabular-nums">
						{stat.value === undefined ? '–' : count.format(stat.value)}
					</dd>
				</div>
			{/each}
		</dl>
	{/if}
	<div class="flex flex-wrap items-center gap-1.5 border-t bg-muted/30 px-4 py-2.5">
		{@render actions()}
	</div>
</div>
