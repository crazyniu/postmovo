<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { formatVideoDuration } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Attachment } from '#lib/postmovo/composer/attachment.ts';
	import MediaStill from '#lib/postmovo/composer/media-still.svelte';
	import UploadProgress from '#lib/postmovo/composer/upload-progress.svelte';
	import type { ComposerMedia } from './compose/media.svelte.ts';
	import ComposerMediaActions from './composer-media-actions.svelte';

	interface Props {
		media: ComposerMedia;
		file: Attachment;
		/** The only file, a cell of the grid, or the wide cell of three. */
		shape: 'single' | 'cell' | 'wide';
		altTexts: Map<string, string>;
		altTextMaxLength?: number;
		onPreview: (button: HTMLButtonElement) => void;
		onRemove: () => void;
	}

	let { media, file, shape, altTexts, altTextMaxLength, onPreview, onRemove }: Props = $props();

	const mediaId = $derived(file.mediaId);
	const upload = $derived(file.upload);
	const durationMs = $derived(
		(upload ? media.localVideos.get(upload.id) : media.mediaPreviewMetadata.get(mediaId))
			?.durationMs
	);
</script>

<div
	tabindex="-1"
	data-composer-media-id={mediaId || undefined}
	data-testid={upload ? 'composer-paste-upload' : undefined}
	data-status={upload?.status}
	class={[
		'relative min-w-0 self-start rounded-lg focus-visible:outline-ring',
		shape === 'wide' && 'col-span-2'
	]}
>
	<button
		type="button"
		class={[
			'relative flex w-full items-center justify-center overflow-hidden rounded-lg bg-muted/30 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
			!file.video && 'cursor-zoom-in',
			shape === 'cell' && 'aspect-square',
			shape === 'wide' && 'aspect-[2/1]'
		]}
		aria-label={file.video ? m.preview_video_play() : m.compose_image_preview()}
		disabled={!file.src}
		onclick={(event) => onPreview(event.currentTarget)}
	>
		<MediaStill
			{mediaId}
			local={file.local}
			video={file.video}
			alt={altTexts.get(mediaId) ?? ''}
			class={shape === 'single'
				? 'h-auto max-h-[min(48dvh,28rem)] max-w-full object-contain'
				: 'size-full object-contain'}
		/>
		{#if file.video}
			<span
				class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
				aria-hidden="true"><ProtectedIcon icon="play" class="size-7 fill-current" /></span
			>
			{#if durationMs}
				<span
					class="pointer-events-none absolute start-2 bottom-2 rounded bg-black/70 px-1.5 py-0.5 text-xs text-white tabular-nums"
					>{formatVideoDuration(durationMs)}</span
				>
			{/if}
		{/if}
	</button>
	{#if upload}
		<div class="flex items-start gap-1 pt-1">
			<div class="min-w-0 flex-1 py-1.5">
				<UploadProgress {upload} onRetry={() => media.pasteMediaUploadQueue.retry(upload.id)} />
			</div>
			<Button
				variant="ghost"
				size="icon-sm"
				class="text-muted-foreground"
				aria-label={m.media_upload_remove({ name: upload.file.name })}
				onclick={onRemove}><ThemeIcon role="close" class="size-4" /></Button
			>
		</div>
	{:else}
		<ComposerMediaActions
			{mediaId}
			{altTexts}
			{altTextMaxLength}
			captioningIds={media.captioningMediaIds}
			failedCaptionIds={media.failedCaptionMediaIds}
			editing={media.editingAltMediaId === mediaId}
			onAltText={media.setMediaAltText}
			onRetryCaption={media.retryMediaAltText}
			onToggleAlt={() =>
				(media.editingAltMediaId = media.editingAltMediaId === mediaId ? null : mediaId)}
			onDoneAlt={() => (media.editingAltMediaId = null)}
			{onRemove}
		/>
	{/if}
</div>
