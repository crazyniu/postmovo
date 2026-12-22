<script lang="ts">
	// PostMovo fork: a post's first image or video poster, shared by the
	// Publish cards and Community. Without media it shows the fallback, if any.
	import type { Snippet } from 'svelte';
	import MediaPreviewImage from '#lib/components/media-preview-image.svelte';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { publicationPreviewMedia } from '#lib/publication-preview.ts';
	import type { Publication } from './queue.ts';

	let {
		publication,
		class: className = '',
		fallback
	}: { publication: Publication; class?: string; fallback?: Snippet } = $props();

	const media = $derived(publicationPreviewMedia(publication));
	let mediaMissing = $state(false);
</script>

{#if media && !mediaMissing}
	<span class="block shrink-0 overflow-hidden rounded-lg border bg-muted {className}">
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
{:else}
	{@render fallback?.()}
{/if}
