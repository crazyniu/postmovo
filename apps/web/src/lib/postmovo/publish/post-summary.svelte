<script lang="ts">
	// PostMovo fork: what a post says beside the video or picture it went out
	// with. A click plays the video or shows the picture at full size, and a long
	// text is folded so the numbers below stay in sight.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import MediaPreviewImage from '#lib/components/media-preview-image.svelte';
	import { formatVideoDuration } from '#lib/media-presentation.ts';
	import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import MediaStill from '../composer/media-still.svelte';
	import MediaViewer from '../media-viewer.svelte';
	import PlayMark from '../play-mark.svelte';
	import PostThumbnail from './post-thumbnail.svelte';
	import { sharedTitle } from './post-title.ts';
	import PostWords from './post-words.svelte';
	import { postText, type Publication } from './queue.ts';

	let { publication }: { publication: Publication } = $props();

	const blocks = $derived.by(() => {
		const segments = (publication.segments ?? []).filter(
			(segment) => segment.title?.trim() || segment.body.trim()
		);
		if (segments.length) {
			return segments.map((segment) => ({
				id: segment.id,
				title: segment.title?.trim() ?? '',
				body: segment.body.trim()
			}));
		}
		const text = postText(publication);
		return text ? [{ id: 'source', title: '', body: text }] : [];
	});
	const attached = $derived.by(() => {
		const seen = new Set<string>();
		return [
			...(publication.media ?? []),
			...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
		]
			.filter((item) => {
				if (seen.has(item.id)) return false;
				seen.add(item.id);
				return true;
			})
			.map((item) => ({
				key: item.id,
				src: getAuthenticatedMediaByID(item.id),
				video: item.mime_type.startsWith('video/'),
				image: item.mime_type.startsWith('image/'),
				alt: item.alt_text ?? '',
				name: item.original_filename,
				length: item.duration_ms ? formatVideoDuration(item.duration_ms) : '',
				width: item.width,
				height: item.height
			}));
	});
	type Item = (typeof attached)[number];
	const media = $derived(attached.filter((item) => item.video || item.image));
	const files = $derived(attached.filter((item) => !item.video && !item.image));
	const single = $derived(media.length === 1 ? media[0] : undefined);
	let viewer = $state<MediaViewer>();

	// In the video's own shape: an upright one stands higher than a wide one.
	const ratio = $derived(single?.width && single.height ? single.width / single.height : 1);
	const height = $derived(ratio > 1.2 ? 112 : 144);
	const width = $derived(Math.round(height * Math.min(1.78, Math.max(0.56, ratio))));

	// Six lines, as high as an upright video beside them.
	const foldAt = 144;
	let words = $state(0);
	let unfolded = $state(false);
	// A line more is shown rather than hidden behind a button of its own height.
	const long = $derived(words > foldAt + 24);
	const folded = $derived(long && !unfolded);
</script>

{#snippet still(item: Item)}
	{#if item.video}
		<MediaStill mediaId={item.key} video class="size-full object-cover" />
	{:else}
		<MediaPreviewImage mediaId={item.key} alt={item.alt} class="size-full object-cover" />
	{/if}
{/snippet}

{#snippet play(item: Item, size: number)}
	{#if item.video}<PlayMark {size} />{/if}
	{#if item.length}
		<span
			class="pointer-events-none absolute end-1 bottom-1 rounded bg-black/65 px-1 text-xs leading-4 text-white tabular-nums"
			>{item.length}</span
		>
	{/if}
{/snippet}

{#snippet openLabel(item: Item)}
	<span class="sr-only"
		>{item.video ? m.preview_video_play() : m.compose_image_preview()} {item.name}</span
	>
{/snippet}

<div class="rounded-xl border bg-card p-3">
	<div class="flex items-start gap-3">
		{#if single}
			<button
				type="button"
				class="relative shrink-0 overflow-hidden rounded-lg focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
				style:width="{width}px"
				style:height="{height}px"
				onclick={(event) => viewer?.open(single.key, event.currentTarget)}
				data-testid="post-summary-media"
			>
				<!-- The cover that went out, before the file's own picture. -->
				<PostThumbnail {publication} class="size-full">
					{#snippet fallback()}{@render still(single)}{/snippet}
				</PostThumbnail>
				{@render play(single, 40)}
				{@render openLabel(single)}
			</button>
		{/if}
		<div class="min-w-0 flex-1">
			<div
				class={['relative', folded && 'overflow-hidden']}
				style:max-height={folded ? `${foldAt}px` : undefined}
			>
				<div class="space-y-3" bind:offsetHeight={words}>
					{#each blocks as block, index (block.id)}
						{@const title = index === 0 ? sharedTitle(publication) || block.title : block.title}
						<div class={[index > 0 && 'border-t pt-3']}>
							{#if title}<p dir="auto" class="mb-1 font-semibold">{title}</p>{/if}
							{#if block.body}<PostWords {publication} text={block.body} />{/if}
						</div>
					{:else}
						<p class="text-muted-foreground">{m.common_untitled_post()}</p>
					{/each}
				</div>
				{#if folded}
					<span
						class="pointer-events-none absolute inset-x-0 bottom-0 h-8 bg-linear-to-t from-card"
						aria-hidden="true"
					></span>
				{/if}
			</div>
			{#if long}
				<button
					type="button"
					class="mt-1 rounded-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					aria-expanded={unfolded}
					onclick={() => (unfolded = !unfolded)}
					>{unfolded ? m.links_show_less() : m.common_show_more()}</button
				>
			{/if}
		</div>
	</div>
	{#if media.length > 1}
		<ul class="mt-3 flex flex-wrap gap-2">
			{#each media as item (item.key)}
				<li>
					<button
						type="button"
						class="relative block size-20 overflow-hidden rounded-lg border bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						onclick={(event) => viewer?.open(item.key, event.currentTarget)}
						data-testid="post-summary-media"
					>
						{@render still(item)}
						{@render play(item, 28)}
						{@render openLabel(item)}
					</button>
				</li>
			{/each}
		</ul>
	{/if}
	{#each files as file (file.key)}
		<a
			href={file.src}
			target="_blank"
			rel="noopener"
			class="mt-3 flex w-fit max-w-full items-center gap-2 rounded-sm underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		>
			<ThemeIcon role="file" class="size-4 shrink-0 text-muted-foreground" />
			<span class="truncate">{file.name || m.compose_uploaded_media()}</span>
		</a>
	{/each}
</div>
<MediaViewer bind:this={viewer} items={media} />
