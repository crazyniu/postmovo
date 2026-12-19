<script lang="ts">
	// PostMovo fork: one post on the Publish page, as Buffer's card: the
	// channel and format, the video's title and text with its settings as
	// chips, the video frame, the post's numbers once sent, then a footer with
	// what to know about the post on the start side and its actions on the end.
	import type { Snippet } from 'svelte';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { renditionTitle } from './calendar.ts';
	import { hasFirstComment, videoFormat, videoPrivacy } from './post-details.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import { postText, postVideo, type Publication, type Rendition } from './queue.ts';

	let {
		publication,
		rendition,
		channel,
		channelName,
		href,
		tone = 'default',
		editable = false,
		meta,
		actions,
		stats,
		tags = []
	}: {
		publication: Publication;
		rendition?: Rendition;
		channel?: SocialAccount;
		channelName: string;
		href: string;
		/** `muted`: the post is no longer on its network (#108). */
		tone?: 'default' | 'warning' | 'error' | 'muted';
		/** The link opens the post in the composer dialog. */
		editable?: boolean;
		meta?: Snippet;
		actions?: Snippet;
		/** The post's numbers once sent, between the post and its footer. */
		stats?: Snippet;
		tags?: readonly Tag[];
	} = $props();

	const title = $derived(rendition ? renditionTitle(rendition) : '');
	const text = $derived(
		postText(publication, rendition) || (title ? '' : m.common_untitled_post())
	);
	const video = $derived(postVideo(publication));
	const format = $derived(rendition ? videoFormat(rendition, Boolean(video)) : null);
	const privacy = $derived(rendition ? videoPrivacy(rendition) : null);
	const firstComment = $derived(rendition ? hasFirstComment(rendition) : false);
	const privacyLabel = $derived(
		privacy === 'public'
			? m.preview_public()
			: privacy === 'unlisted'
				? m.postmovo_privacy_unlisted()
				: privacy === 'private'
					? m.postmovo_privacy_private()
					: ''
	);
	const duration = $derived.by(() => {
		const seconds = Math.round((video?.duration_ms ?? 0) / 1000);
		if (seconds <= 0) return '';
		return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
	});
	// Shorts stand upright, other videos lie wide, pictures are square.
	const frame = $derived(
		format === 'short'
			? 'h-32 w-[4.5rem] sm:h-36 sm:w-20'
			: video
				? 'h-[4.5rem] w-32 sm:h-24 sm:w-[10.5rem]'
				: 'size-16 sm:size-20'
	);
	const chip =
		'inline-flex items-center gap-1 rounded-md border bg-background px-1.5 py-0.5 text-xs text-muted-foreground';
</script>

<article
	class={[
		'min-w-0 overflow-hidden rounded-xl border bg-card text-card-foreground',
		tone === 'warning' && 'border-warning/60',
		tone === 'error' && 'border-destructive/50',
		tone === 'muted' && 'bg-muted/40'
	]}
	data-testid="publish-post-card"
>
	<div class="flex gap-3 p-3 sm:gap-4 sm:p-4">
		<div class="min-w-0 flex-1">
			<div class="flex min-w-0 items-center gap-2 text-sm font-medium">
				<SocialAccountAvatar
					name={channelName}
					platform={rendition?.platform ?? channel?.platform ?? ''}
					avatarUrl={channel?.account_avatar_url}
					size="sm"
				/>
				<span class="truncate">{channelName}</span>
				{#if format}
					<span class={chip} data-testid="post-format"
						>{format === 'short' ? m.postmovo_format_short() : m.common_video()}</span
					>
				{/if}
			</div>
			<a
				{href}
				data-composer-modal={editable || undefined}
				class="mt-2 block rounded-sm focus-visible:outline-2 focus-visible:outline-ring"
				data-testid="post-card-body"
			>
				{#if title}
					<span dir="auto" class="line-clamp-2 text-[15px] leading-snug font-semibold break-words"
						>{title}</span
					>
				{/if}
				{#if text}
					<span
						dir="auto"
						class={[
							'block text-sm leading-6 break-words whitespace-pre-line',
							title ? 'mt-1 line-clamp-3 text-muted-foreground' : 'line-clamp-4 text-foreground'
						]}>{text}</span
					>
				{/if}
			</a>
			{#if privacyLabel || firstComment || tags.length}
				<div class="mt-2.5 flex flex-wrap gap-1">
					{#if privacyLabel}<span class={chip}>{privacyLabel}</span>{/if}
					{#if firstComment}<span class={chip}>{m.publishing_setting_first_comment()}</span>{/if}
					{#each tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
				</div>
			{/if}
		</div>
		<span class={['relative shrink-0 self-start', tone === 'muted' && 'opacity-60 grayscale']}>
			<PostThumbnail {publication} class={`block ${frame}`}>
				{#snippet fallback()}
					{#if video}<span class={`block rounded-lg border bg-foreground/70 ${frame}`}></span>{/if}
				{/snippet}
			</PostThumbnail>
			{#if video}
				<span
					class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
					aria-hidden="true"><ProtectedIcon icon="play" class="size-5 fill-current" /></span
				>
				{#if duration}
					<span
						class="absolute end-1 bottom-1 rounded bg-black/60 px-1 text-[10.5px] text-white tabular-nums"
						>{duration}</span
					>
				{/if}
			{/if}
		</span>
	</div>
	{@render stats?.()}
	{#if meta || actions}
		<div
			class="flex flex-wrap items-center gap-x-3 gap-y-2 border-t bg-muted/30 px-3 py-2 text-xs text-muted-foreground sm:px-4"
		>
			<div class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
				{@render meta?.()}
			</div>
			{#if actions}
				<div class="ms-auto flex shrink-0 items-center gap-1.5">{@render actions()}</div>
			{/if}
		</div>
	{/if}
</article>
