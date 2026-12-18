<script lang="ts">
	// PostMovo fork: one post on the Publish page, as Buffer's queue card:
	// the channel, the text and first image, then a footer with what to know
	// about the post on the start side and its actions on the end side.
	import type { Snippet } from 'svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import MediaPreviewImage from '#lib/components/media-preview-image.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { publicationPreviewMedia } from '#lib/publication-preview.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { postText, type Publication } from './queue.ts';
	import type { Rendition } from './queue.ts';

	let {
		publication,
		rendition,
		channel,
		channelName,
		href,
		tone = 'default',
		meta,
		actions
	}: {
		publication: Publication;
		rendition?: Rendition;
		channel?: SocialAccount;
		channelName: string;
		href: string;
		tone?: 'default' | 'warning' | 'error';
		meta?: Snippet;
		actions?: Snippet;
	} = $props();

	const text = $derived(postText(publication, rendition) || m.common_untitled_post());
	const media = $derived(publicationPreviewMedia(publication));
	let mediaMissing = $state(false);
</script>

<article
	class={[
		'min-w-0 overflow-hidden rounded-xl border bg-card text-card-foreground',
		tone === 'warning' && 'border-warning/60',
		tone === 'error' && 'border-destructive/50'
	]}
	data-testid="publish-post-card"
>
	<div class="flex gap-3 p-3 sm:p-4">
		<div class="min-w-0 flex-1">
			<div class="flex min-w-0 items-center gap-2 text-sm font-medium">
				<SocialAccountAvatar
					name={channelName}
					platform={rendition?.platform ?? channel?.platform ?? ''}
					avatarUrl={channel?.account_avatar_url}
					size="sm"
				/>
				<span class="truncate">{channelName}</span>
			</div>
			<a
				{href}
				dir="auto"
				class="mt-2 line-clamp-4 block rounded-sm text-sm leading-6 break-words whitespace-pre-line text-foreground focus-visible:outline-2 focus-visible:outline-ring"
			>
				{text}
			</a>
		</div>
		{#if media && !mediaMissing}
			<span class="size-16 shrink-0 overflow-hidden rounded-lg border bg-muted sm:size-20">
				{#if media.poster_thumbnail_url}
					<img
						src={getAuthenticatedMediaURL(media.poster_thumbnail_url)}
						alt=""
						loading="lazy"
						class="size-full object-cover"
						onerror={() => (mediaMissing = true)}
					/>
				{:else}
					<MediaPreviewImage
						mediaId={media.id}
						alt=""
						class="size-full object-cover"
						onMissing={() => (mediaMissing = true)}
					/>
				{/if}
			</span>
		{/if}
	</div>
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
