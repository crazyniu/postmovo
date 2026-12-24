<script lang="ts">
	import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
	import { attachments, type Attachment } from '#lib/postmovo/composer/attachment.ts';
	import VideoAttachment from '#lib/postmovo/composer/video-attachment.svelte';
	import UploadList from '#lib/postmovo/composer/upload-list.svelte';
	import type { CoverView } from '#lib/postmovo/composer/video-cover.svelte.ts';
	import MediaViewer from '#lib/postmovo/media-viewer.svelte';
	import type { ComposerMedia } from './compose/media.svelte.ts';
	import ComposerMediaTile from './composer-media-tile.svelte';
	import GridAltEditor from './grid-alt-editor.svelte';

	interface Props {
		media: ComposerMedia;
		mediaIds: string[];
		uploads: PasteMediaUploadItem[];
		altTexts: Map<string, string>;
		altTextMaxLength?: number;
		/** The cover of the post's video, where it can be chosen. */
		cover?: CoverView;
		onRemove: (mediaIndex: number) => void;
	}

	let { media, mediaIds, uploads, altTexts, altTextMaxLength, cover, onRemove }: Props = $props();

	const files = $derived(attachments(media, mediaIds, uploads));
	const video = $derived(files.length === 1 && files[0].video ? files[0] : null);

	// The file whose description is being written, below the pictures.
	const described = $derived(
		files.find((file) => file.mediaId && file.mediaId === media.editingAltMediaId)?.mediaId
	);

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
		<div class="space-y-3 pb-2.5">
			<div data-slot="media-tiles">
				{#each files as file, index (file.key)}
					<ComposerMediaTile
						{media}
						{file}
						{altTexts}
						onPreview={(button) => viewer?.open(file.key, button)}
						onRemove={() => remove(index)}
					/>
				{/each}
			</div>
			<UploadList
				uploads={uploads.filter((upload) => upload.status === 'failed')}
				queue={media.pasteMediaUploadQueue}
			/>
			{#if described}
				<GridAltEditor
					mediaId={described}
					value={altTexts.get(described) ?? ''}
					maxLength={altTextMaxLength}
					captioning={media.captioningMediaIds.has(described)}
					captionFailed={media.failedCaptionMediaIds.has(described)}
					onChange={(value) => media.setMediaAltText(described, value)}
					onRetryCaption={() => media.retryMediaAltText(described)}
					onDone={() => (media.editingAltMediaId = null)}
				/>
			{/if}
		</div>
	{/if}

	<MediaViewer
		bind:this={viewer}
		items={files.map((file) => ({ ...file, ...sizeOf(file), alt: altTexts.get(file.mediaId) }))}
	/>
{/if}
