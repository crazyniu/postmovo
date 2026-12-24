<script lang="ts">
	// A post's picture in a list: its cover with a mark for a video, and how
	// many more it has. A post of words alone has none.
	import PlayMark from '../play-mark.svelte';
	import { postCover } from './post-cover.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import { postVideo, type Publication } from './queue.ts';

	let { publication, size }: { publication: Publication; size: number } = $props();

	const video = $derived(Boolean(postVideo(publication)));
	const count = $derived(
		new Set(
			[
				...(publication.media ?? []),
				...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
			].map((item) => item.id)
		).size
	);
	const small = $derived(size < 40);
</script>

{#if video || postCover(publication)}
	<span class="relative shrink-0" style:width="{size}px" style:height="{size}px">
		<PostThumbnail {publication} class="size-full">
			{#snippet fallback()}
				<span class="block size-full rounded-lg bg-muted"></span>
			{/snippet}
		</PostThumbnail>
		{#if video}<PlayMark size={small ? 14 : 26} />{/if}
		{#if count > 1 && !small}
			<span
				class="absolute end-0.5 bottom-0.5 rounded-sm bg-black/65 px-1 text-xs leading-4 text-white tabular-nums"
				aria-hidden="true">+{count - 1}</span
			>
		{/if}
	</span>
{/if}
