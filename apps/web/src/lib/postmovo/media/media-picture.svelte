<script lang="ts">
	// The picture of a file: its thumbnail, a video's cover or its first frame,
	// or a sign for a sound. Files in the trash only keep their small pictures.
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import MediaThumbnail from '#lib/components/media-thumbnail.svelte';
	import { isAudio, isImage, isVideo, type MediaItem } from '#lib/media-presentation.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { fileName, isGone } from './media-words.ts';

	let {
		media,
		tier = 'md',
		class: className = 'size-full object-cover'
	}: { media: MediaItem; tier?: 'sm' | 'md'; class?: string } = $props();

	const trashed = $derived(Boolean(media.trashed_at));
	const still = $derived.by(() => {
		if (isImage(media.mime_type))
			return `/media/${media.id}/thumb/${tier}${trashed ? '?trash=1' : ''}`;
		return trashed && media.poster_thumbnail_url
			? `${media.poster_thumbnail_url}?trash=1`
			: undefined;
	});
</script>

{#if isGone(media)}
	<ThemeIcon role="delete" class="size-1/3 max-h-8 opacity-50" />
{:else if isImage(media.mime_type) || isVideo(media.mime_type)}
	<MediaThumbnail item={media} {still} fallbackAlt={fileName(media)} class={className}>
		{#snippet noStill()}
			{#if !trashed && isVideo(media.mime_type) && media.processing_status === 'ready'}
				<video
					src={getAuthenticatedMediaURL(media.url)}
					class={className}
					muted
					playsinline
					preload="metadata"
				></video>
			{:else}
				<ThemeIcon
					role={trashed ? 'delete' : isVideo(media.mime_type) ? 'video' : 'image'}
					class="size-1/3 max-h-8 opacity-50"
				/>
			{/if}
		{/snippet}
	</MediaThumbnail>
{:else if isAudio(media.mime_type)}
	<ProtectedIcon icon="media-audio" class="size-1/3 max-h-10 opacity-50" />
{:else}
	<ThemeIcon role="image" class="size-1/3 max-h-10 opacity-50" />
{/if}
