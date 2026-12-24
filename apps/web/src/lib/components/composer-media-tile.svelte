<script lang="ts">
	// One attached file as a small square: a click opens it large, the corners
	// remove it and say whether it is described.
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { formatVideoDuration } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Attachment } from '#lib/postmovo/composer/attachment.ts';
	import MediaStill from '#lib/postmovo/composer/media-still.svelte';
	import PlayMark from '#lib/postmovo/play-mark.svelte';
	import type { ComposerMedia } from './compose/media.svelte.ts';
	import ProgressMeter from './progress-meter.svelte';

	interface Props {
		media: ComposerMedia;
		file: Attachment;
		altTexts: Map<string, string>;
		onPreview: (button: HTMLButtonElement) => void;
		onRemove: () => void;
	}

	let { media, file, altTexts, onPreview, onRemove }: Props = $props();

	const mediaId = $derived(file.mediaId);
	const upload = $derived(file.upload);
	const name = $derived(
		upload?.file.name ||
			media.mediaPreviewMetadata.get(mediaId)?.fileName ||
			m.compose_uploaded_media()
	);
	const durationMs = $derived(
		(upload ? media.localVideos.get(upload.id) : media.mediaPreviewMetadata.get(mediaId))
			?.durationMs
	);
	const editingAlt = $derived(Boolean(mediaId) && media.editingAltMediaId === mediaId);
	const captioning = $derived(media.captioningMediaIds.has(mediaId));
	const altLabel = $derived(
		captioning
			? m.compose_alt_text_generating()
			: altTexts.get(mediaId)
				? m.media_alt_text()
				: m.media_add_alt_text()
	);
</script>

<div
	data-slot="media-tile"
	tabindex="-1"
	role="group"
	aria-label={name}
	data-composer-media-id={mediaId || undefined}
	data-testid={upload ? 'composer-paste-upload' : 'composer-media-tile'}
	data-status={upload?.status}
	aria-busy={media.fittingImageId === mediaId && mediaId ? true : undefined}
>
	<button
		type="button"
		data-slot="media-tile-picture"
		aria-label={file.video ? m.preview_video_play() : m.compose_image_preview()}
		disabled={!file.src}
		onclick={(event) => onPreview(event.currentTarget)}
	>
		<MediaStill
			{mediaId}
			local={file.local}
			video={file.video}
			alt={altTexts.get(mediaId) ?? ''}
			class="size-full object-cover"
		/>
		{#if file.video}
			<PlayMark size={28} />
			{#if durationMs}
				<span data-slot="media-tile-mark">{formatVideoDuration(durationMs)}</span>
			{/if}
		{/if}
	</button>
	<button
		type="button"
		data-slot="media-tile-remove"
		aria-label={m.media_upload_remove({ name })}
		title={m.compose_remove_media()}
		onclick={onRemove}><ThemeIcon role="close" class="size-3.5" /></button
	>
	{#if upload}
		{#if upload.status !== 'failed'}
			<ProgressMeter
				class="absolute inset-x-1.5 bottom-1.5 h-1"
				fraction={upload.status === 'queued' ? 0 : upload.progress}
				label={name}
				phase={upload.stage}
			/>
		{/if}
	{:else}
		<button
			type="button"
			data-slot="media-tile-alt"
			data-described={altTexts.get(mediaId) ? '' : undefined}
			aria-label={altLabel}
			title={altLabel}
			aria-expanded={editingAlt}
			onclick={() => (media.editingAltMediaId = editingAlt ? null : mediaId)}
		>
			{#if captioning || media.fittingImageId === mediaId}
				<ProtectedIcon icon="loading" class="size-3.5 animate-spin motion-reduce:animate-none" />
			{:else}
				{m.compose_alt_short()}
			{/if}
		</button>
	{/if}
</div>
