<script lang="ts">
	// PostMovo fork: the one video of a post. The same card stands from the moment
	// the file is chosen until the post goes out, so nothing jumps when the upload ends.
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ComposerMedia } from '#lib/components/compose/media.svelte.ts';
	import GridAltEditor from '#lib/components/grid-alt-editor.svelte';
	import TruncatedText from '#lib/components/truncated-text.svelte';
	import { formatSize, formatVideoDuration } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Attachment } from './attachment.ts';
	import MediaStill from './media-still.svelte';
	import UploadProgress from './upload-progress.svelte';
	import type { VideoCover } from './video-cover.svelte.ts';

	interface Props {
		media: ComposerMedia;
		file: Attachment;
		altTexts: ReadonlyMap<string, string>;
		altTextMaxLength?: number;
		cover?: VideoCover;
		onPlay: (button: HTMLButtonElement) => void;
		onRemove: () => void;
	}

	let { media, file, altTexts, altTextMaxLength, cover, onPlay, onRemove }: Props = $props();

	const mediaId = $derived(file.mediaId);
	const upload = $derived(file.upload);
	const stored = $derived(media.mediaPreviewMetadata.get(mediaId));
	const facts = $derived(upload ? media.localVideos.get(upload.id) : stored);
	const name = $derived(upload?.file.name || stored?.fileName || m.compose_uploaded_media());
	const size = $derived(upload?.file.size ?? media.mediaSizes.get(mediaId) ?? 0);
	const details = $derived(
		[
			facts?.durationMs ? formatVideoDuration(facts.durationMs) : '',
			facts?.width && facts.height ? `${facts.width} × ${facts.height}` : '',
			size ? formatSize(size, { maximumFractionDigits: 0 }) : ''
		].filter(Boolean)
	);
	// 112 pixels high, as wide as the video, within reason.
	const width = $derived(
		Math.round(112 * Math.min(1.78, Math.max(0.56, (facts?.width || 16) / (facts?.height || 9))))
	);
	const editingAlt = $derived(Boolean(mediaId) && media.editingAltMediaId === mediaId);
</script>

<div
	class="mb-3"
	tabindex="-1"
	role="group"
	aria-label={name}
	aria-busy={upload ? upload.status !== 'failed' : undefined}
	data-composer-media-id={mediaId || undefined}
	data-testid="composer-video"
	data-status={upload?.status ?? 'ready'}
>
	<div class="flex gap-3">
		<button
			type="button"
			class="relative h-28 shrink-0 overflow-hidden rounded-lg bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			style:width="{width}px"
			aria-label={m.preview_video_play()}
			onclick={(event) => onPlay(event.currentTarget)}
		>
			<MediaStill
				{mediaId}
				local={file.local}
				video
				cover={cover?.current}
				class="size-full object-cover"
			/>
			<span
				class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
				aria-hidden="true"><ProtectedIcon icon="play" class="size-6 fill-current" /></span
			>
		</button>
		<div class="flex min-w-0 flex-1 flex-col justify-between">
			<div class="flex items-start gap-2">
				<div class="min-w-0 flex-1">
					<TruncatedText as="p" text={name} class="text-sm font-medium" />
					<p class="mt-0.5 min-h-5 text-xs text-muted-foreground tabular-nums">
						{details.join(' · ')}
					</p>
				</div>
				<Button
					variant="ghost"
					size="icon-sm"
					class="-mt-1 text-muted-foreground"
					aria-label={m.media_upload_remove({ name })}
					onclick={onRemove}><ThemeIcon role="close" class="size-4" /></Button
				>
			</div>
			<div class="space-y-2">
				{#if upload}
					<UploadProgress {upload} onRetry={() => media.pasteMediaUploadQueue.retry(upload.id)} />
				{/if}
				{#if upload?.status !== 'failed'}
					<div class="flex min-h-8 flex-wrap gap-2">
						{#if cover?.channels.length}
							<Button variant="outline" size="sm" onclick={() => cover.edit()}>
								<ThemeIcon role="image" class="size-3.5" />{m.compose_cover()}
							</Button>
						{/if}
						{#if mediaId}
							<Button
								variant="outline"
								size="sm"
								aria-expanded={editingAlt}
								onclick={() => (media.editingAltMediaId = editingAlt ? null : mediaId)}
							>
								{#if altTexts.get(mediaId)}<ThemeIcon role="check" class="size-3.5" />{/if}
								{m.media_alt_text()}
							</Button>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
	{#if editingAlt}
		<div class="mt-3">
			<GridAltEditor
				variant="panel"
				{mediaId}
				value={altTexts.get(mediaId) ?? ''}
				maxLength={altTextMaxLength}
				onChange={(value) => media.setMediaAltText(mediaId, value)}
			/>
		</div>
	{/if}
</div>
