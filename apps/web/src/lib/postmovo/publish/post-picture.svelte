<script lang="ts">
	// A post's picture in a list: its cover with a mark for a video, and how
	// many more it has. A post of words alone has none. With a name it is a
	// button that shows the pictures and videos at full size.
	import { tick } from 'svelte';
	import { andMore } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import MediaViewer from '../media-viewer.svelte';
	import PlayMark from '../play-mark.svelte';
	import { postCover } from './post-cover.ts';
	import { postViewables } from './post-media.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import { postVideo, type Publication } from './queue.ts';

	let {
		publication,
		size,
		name = ''
	}: {
		publication: Publication;
		size: number;
		/** What the post is called, where its picture can be opened. */
		name?: string;
	} = $props();

	const viewables = $derived(name ? postViewables(publication) : []);
	const openLabel = $derived(
		`${viewables[0]?.video ? m.preview_video_play() : m.compose_image_preview()}: ${name}`
	);
	// A list has many posts, so each gets its large view with the first click.
	let viewer = $state<MediaViewer>();
	let viewing = $state(false);
	async function view(button: HTMLButtonElement) {
		viewing = true;
		await tick();
		if (viewables[0]) viewer?.open(viewables[0].key, button);
	}

	const video = $derived(viewables.some((item) => item.video) || Boolean(postVideo(publication)));
	const count = $derived(
		viewables.length ||
			new Set(
				[
					...(publication.media ?? []),
					...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
				].map((item) => item.id)
			).size
	);
	const small = $derived(size < 40);
</script>

{#snippet picture()}
	<span class="relative block shrink-0" style:width="{size}px" style:height="{size}px">
		<PostThumbnail {publication} class="size-full">
			{#snippet fallback()}
				<span class="block size-full rounded-lg bg-muted"></span>
			{/snippet}
		</PostThumbnail>
		{#if video}<PlayMark size={small ? 14 : 26} />{/if}
		{#if count > 1 && !small}
			<span
				class="absolute end-0.5 bottom-0.5 rounded-sm bg-black/65 px-1 text-xs leading-4 text-white tabular-nums"
				aria-hidden="true">{andMore(count - 1)}</span
			>
		{/if}
	</span>
{/snippet}

{#if video || postCover(publication)}
	{#if viewables.length}
		<button
			type="button"
			data-above
			class="shrink-0 cursor-zoom-in rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
			aria-label={openLabel}
			onclick={(event) => void view(event.currentTarget)}
			data-testid="post-picture-open">{@render picture()}</button
		>
		{#if viewing}<MediaViewer bind:this={viewer} items={viewables} />{/if}
	{:else}{@render picture()}{/if}
{/if}
