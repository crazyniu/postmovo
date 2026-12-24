<script lang="ts">
	import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
	import { attachments, type Attachment } from '#lib/postmovo/composer/attachment.ts';
	import VideoAttachment from '#lib/postmovo/composer/video-attachment.svelte';
	import type { VideoCover } from '#lib/postmovo/composer/video-cover.svelte.ts';
	import MediaViewer from '#lib/postmovo/media-viewer.svelte';
	import type { ComposerMedia } from './compose/media.svelte.ts';
	import ComposerMediaTile from './composer-media-tile.svelte';

	interface Props {
		media: ComposerMedia;
		mediaIds: string[];
		uploads: PasteMediaUploadItem[];
		altTexts: Map<string, string>;
		altTextMaxLength?: number;
		/** The cover of the post's video, where it can be chosen. */
		cover?: VideoCover;
		onRemove: (mediaIndex: number) => void;
	}

	let { media, mediaIds, uploads, altTexts, altTextMaxLength, cover, onRemove }: Props = $props();

	const files = $derived(attachments(media, mediaIds, uploads));
	const video = $derived(files.length === 1 && files[0].video ? files[0] : null);

	let viewer = $state<MediaViewer>();
	function sizeOf({ mediaId, upload }: Attachment) {
		const facts = upload
			? media.localVideos.get(upload.id)
			: media.mediaPreviewMetadata.get(mediaId);
		return { width: facts?.width, height: facts?.height };
	}
	function remove(index: number) {
		const upload = files[index].upload;
		if (upload) media.pasteMediaUploadQueue.remove(upload.id);
		else onRemove(index);
	}
</script>

{#if files.length > 0}
	{#if video}
		<VideoAttachment
			{media}
			file={video}
			{altTexts}
			{altTextMaxLength}
			{cover}
			onPlay={(button) => viewer?.open(video.key, button)}
			onRemove={() => remove(0)}
		/>
	{:else}
		<div class="mb-3 {files.length === 1 ? '' : 'grid grid-cols-2 gap-1.5'}">
			{#each files as file, index (file.key)}
				<ComposerMediaTile
					{media}
					{file}
					shape={files.length === 1
						? 'single'
						: files.length === 3 && index === 0
							? 'wide'
							: 'cell'}
					{altTexts}
					{altTextMaxLength}
					onPreview={(button) => viewer?.open(file.key, button)}
					onRemove={() => remove(index)}
				/>
			{/each}
		</div>
	{/if}

	<MediaViewer
		bind:this={viewer}
		items={files.map((file) => ({ ...file, ...sizeOf(file), alt: altTexts.get(file.mediaId) }))}
	/>
{/if}
