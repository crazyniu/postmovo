<script lang="ts">
	// PostMovo fork: a post's cover, shared by the Publish cards, the calendar
	// and Community. Without one it shows the fallback, if any.
	import type { Snippet } from 'svelte';
	import MediaPreviewImage from '#lib/components/media-preview-image.svelte';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { postCover } from './post-cover.ts';
	import type { Publication, Rendition } from './queue.ts';

	let {
		publication,
		renditions,
		class: className = '',
		fallback
	}: {
		publication: Publication;
		/** The channels the cover is for; without them, all of the post's. */
		renditions?: readonly Rendition[];
		class?: string;
		fallback?: Snippet;
	} = $props();

	const cover = $derived(postCover(publication, renditions));
	const source = $derived(cover?.url ?? cover?.mediaId ?? '');
	let missing = $state('');
	// Upright videos keep the upper part, where faces and titles are.
	const look = 'size-full object-cover object-[50%_30%]';
</script>

{#if cover && missing !== source}
	<span class="block shrink-0 overflow-hidden rounded-lg border bg-muted {className}">
		{#if cover.url}
			<img
				src={getAuthenticatedMediaURL(cover.url)}
				alt=""
				loading="lazy"
				class={look}
				onerror={() => (missing = source)}
			/>
		{:else if cover.mediaId}
			<MediaPreviewImage
				mediaId={cover.mediaId}
				alt=""
				class={look}
				onMissing={() => (missing = source)}
			/>
		{/if}
	</span>
{:else}
	{@render fallback?.()}
{/if}
