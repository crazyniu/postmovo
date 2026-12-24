<script lang="ts">
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { attachments } from '#lib/postmovo/composer/attachment.ts';
	import VideoAttachment from '#lib/postmovo/composer/video-attachment.svelte';
	import type { VideoCover } from '#lib/postmovo/composer/video-cover.svelte.ts';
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

	let selected = $state('');
	let opener: HTMLButtonElement | undefined;
	let zoomed = $state(false);
	const position = $derived(files.findIndex((file) => file.key === selected));
	const shown = $derived(files[position]);
	function show(key: string, button?: HTMLButtonElement) {
		selected = key;
		zoomed = false;
		if (button) opener = button;
	}
	function step(delta: number) {
		show(files[(position + delta + files.length) % files.length].key);
	}
	function remove(index: number) {
		const upload = files[index].upload;
		if (upload) media.pasteMediaUploadQueue.remove(upload.id);
		else onRemove(index);
	}
	function handleKey(event: KeyboardEvent) {
		if (files.length < 2 || (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight')) return;
		// The player uses the same keys to seek.
		if (event.target instanceof HTMLVideoElement) return;
		event.preventDefault();
		const rtl =
			event.currentTarget instanceof HTMLElement &&
			getComputedStyle(event.currentTarget).direction === 'rtl';
		step((event.key === 'ArrowRight') !== rtl ? 1 : -1);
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
			onPlay={(button) => show(video.key, button)}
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
					onPreview={(button) => show(file.key, button)}
					onRemove={() => remove(index)}
				/>
			{/each}
		</div>
	{/if}

	<Dialog.Root
		open={position >= 0}
		onOpenChange={(open) => {
			if (!open) show('');
		}}
	>
		<Dialog.Content
			class="gap-2 p-3 sm:max-w-[min(90vw,70rem)]"
			onkeydown={handleKey}
			onCloseAutoFocus={(event) => {
				if (!opener?.isConnected) return;
				event.preventDefault();
				opener.focus({ preventScroll: true });
				opener = undefined;
			}}
		>
			<Dialog.Header class="flex min-h-8 justify-center">
				<Dialog.Title class="pe-10 text-sm"
					>{shown?.video ? m.preview_video_preview() : m.compose_image_preview()}</Dialog.Title
				>
			</Dialog.Header>
			{#if shown?.video}
				<!-- svelte-ignore a11y_media_has_caption -->
				<video
					src={shown.src}
					class="mx-auto max-h-[70dvh] max-w-full rounded-md bg-black"
					controls
					autoplay
					playsinline
				></video>
			{:else if shown}
				<div class="max-h-[70dvh] overflow-auto rounded-md bg-muted/30">
					<button
						type="button"
						class={zoomed
							? 'block w-max min-w-full cursor-zoom-out'
							: 'block w-full cursor-zoom-in'}
						aria-label={zoomed ? m.common_zoom_out() : m.common_zoom_in()}
						onclick={() => (zoomed = !zoomed)}
					>
						<img
							src={shown.src}
							alt={altTexts.get(shown.mediaId) ?? ''}
							class={zoomed
								? 'mx-auto max-w-none'
								: 'mx-auto max-h-[70dvh] max-w-full object-contain'}
						/>
					</button>
				</div>
			{/if}
			{#if files.length > 1}
				<div class="flex items-center justify-center gap-3">
					<Button
						size="icon"
						variant="ghost"
						aria-label={m.media_previous_item()}
						onclick={() => step(-1)}><ThemeIcon role="chevron-left" /></Button
					>
					<span class="text-sm tabular-nums" aria-live="polite"
						>{position + 1} / {files.length}</span
					>
					<Button
						size="icon"
						variant="ghost"
						aria-label={m.media_next_item()}
						onclick={() => step(1)}><ThemeIcon role="chevron-right" /></Button
					>
				</div>
			{/if}
		</Dialog.Content>
	</Dialog.Root>
{/if}
