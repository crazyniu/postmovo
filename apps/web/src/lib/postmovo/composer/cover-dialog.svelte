<script lang="ts">
	// PostMovo fork: one place to choose a video's cover: a moment of the video,
	// or a picture from this device or the media library.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Slider } from '@openpost/ui/components/slider';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { untrack } from 'svelte';
	import FileUploadButton from '#lib/components/file-upload-button.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import MediaPicker from '#lib/components/media-picker.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import {
		captureVideoFrame,
		clampCoverFrameTimestamp,
		formatCoverFrameTimestamp,
		openVideoFrames
	} from '#lib/video/cover-frame.ts';
	import { coverPicture } from './cover-picture.ts';
	import type { CoverChannel, VideoCover } from './video-cover.svelte.ts';

	interface Props {
		cover: VideoCover;
		channels: readonly CoverChannel[];
		workspaceId: string;
	}

	let { cover, channels, workspaceId }: Props = $props();

	const STRIP = 8;
	const source = untrack(() => channels[0]?.source ?? '');
	const before = untrack(() => cover.coverOfChannels(channels));

	let video = $state<HTMLVideoElement>();
	let durationMs = $state(0);
	let timestampMs = $state(before?.timestampMs ?? 0);
	/** The picture shown instead of a frame: the author's own, new or already stored. */
	let picture = $state.raw<{ src: string; file?: File } | null>(
		before?.pictureId ? { src: getAuthenticatedMediaByID(before.pictureId) } : null
	);
	let changed = $state(false);
	let failed = $state(false);
	let saving = $state(false);
	let error = $state('');
	let strip = $state.raw<string[]>([]);
	let libraryOpen = $state(false);

	const names = (list: readonly CoverChannel[]) =>
		[...new Set(list.map(({ account }) => getPlatformName(account.platform)))].join(', ');
	const frameOnly = $derived(picture ? channels.filter(({ keys }) => !keys.picture) : []);

	// The strip shows the video at a glance; the slider below picks the exact moment.
	$effect(() => {
		let gone = false;
		const urls: string[] = [];
		void (async () => {
			const frames = await openVideoFrames(source);
			try {
				for (let index = 0; index < STRIP && !gone; index++) {
					const at = clampCoverFrameTimestamp(
						(frames.durationMs * (index + 0.5)) / STRIP,
						frames.durationMs
					);
					urls.push(URL.createObjectURL(await captureVideoFrame(frames.video, at, 160)));
					if (!gone) strip = [...urls];
				}
			} finally {
				frames.release();
			}
		})().catch(() => {
			// The slider and the large picture work without the strip.
		});
		return () => {
			gone = true;
			for (const url of urls) URL.revokeObjectURL(url);
		};
	});

	$effect(() => {
		const file = picture?.file;
		const src = picture?.src;
		if (file && src) return () => URL.revokeObjectURL(src);
	});

	function showMoment(next: number) {
		timestampMs = clampCoverFrameTimestamp(next, durationMs);
		picture = null;
		changed = true;
		error = '';
		if (video) video.currentTime = timestampMs / 1000;
	}

	function videoReady() {
		if (!video || !Number.isFinite(video.duration)) return;
		durationMs = Math.round(video.duration * 1000);
		if (before?.timestampMs === undefined) timestampMs = Math.min(1000, durationMs * 0.1);
		video.currentTime = timestampMs / 1000;
	}

	async function choosePicture(file: File) {
		error = '';
		try {
			const ready = await coverPicture(file);
			picture = { src: URL.createObjectURL(ready), file: ready };
			changed = true;
		} catch {
			error = m.media_upload_unsupported({ name: file.name });
		}
	}

	async function chooseFromLibrary(ids: string[]) {
		if (!ids[0]) return;
		try {
			const response = await fetch(getAuthenticatedMediaByID(ids[0]), { mode: 'cors' });
			if (!response.ok) throw new Error(`Media answered ${response.status}`);
			const blob = await response.blob();
			await choosePicture(new File([blob], 'cover.jpg', { type: blob.type }));
		} catch {
			error = m.media_picker_add_failed();
		}
	}

	async function save(remove = false) {
		saving = true;
		error = '';
		try {
			await cover.save(remove ? null : { timestampMs }, remove ? undefined : picture?.file);
		} catch (cause) {
			error = toUserMessage(
				cause,
				picture?.file ? m.compose_upload_failed() : m.compose_cover_frame_apply_failed()
			);
		} finally {
			saving = false;
		}
	}
</script>

<Dialog.Root
	open
	onOpenChange={(open) => {
		if (!open && !saving) cover.editing = null;
	}}
>
	<Dialog.Content class="gap-4 sm:max-w-lg" data-testid="cover-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.compose_cover()}</Dialog.Title>
			<Dialog.Description>{names(channels)}</Dialog.Description>
		</Dialog.Header>

		<div class="grid h-72 place-items-center overflow-hidden rounded-lg bg-muted">
			{#if picture}
				<img src={picture.src} alt={m.compose_cover()} class="max-h-72 max-w-full object-contain" />
			{/if}
			<!-- svelte-ignore a11y_media_has_caption -->
			<video
				bind:this={video}
				src={source}
				crossorigin="anonymous"
				class={['max-h-72 max-w-full object-contain', picture && 'hidden']}
				muted
				playsinline
				preload="auto"
				aria-label={m.preview_video_preview()}
				onloadedmetadata={videoReady}
				onerror={() => (failed = true)}
			></video>
		</div>

		{#if failed}
			<InlineNotice tone="error" size="compact" message={m.compose_cover_frame_load_failed()} />
		{:else}
			<div class="space-y-2" dir="ltr">
				<div
					class="grid h-14 auto-cols-fr grid-flow-col overflow-hidden rounded-md bg-muted"
					role="group"
					aria-label={m.compose_cover_frames()}
				>
					{#each { length: STRIP }, index}
						{@const at = Math.round((durationMs * (index + 0.5)) / STRIP)}
						<button
							type="button"
							class="min-w-0 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
							aria-label={m.compose_cover_frame_choose({ time: formatCoverFrameTimestamp(at) })}
							disabled={!durationMs || saving}
							onclick={() => showMoment(at)}
						>
							{#if strip[index]}<img
									src={strip[index]}
									alt=""
									class="size-full object-cover"
								/>{/if}
						</button>
					{/each}
				</div>
				<Slider
					value={timestampMs}
					min={0}
					max={Math.max(durationMs - 1, 1)}
					step={100}
					disabled={!durationMs || saving}
					ariaLabel={m.compose_cover_frame_time()}
					ariaValueText={formatCoverFrameTimestamp(timestampMs)}
					onValueChange={showMoment}
				/>
			</div>
		{/if}

		<div class="flex flex-wrap items-center gap-2">
			<FileUploadButton
				label={m.common_upload()}
				accept="image/*"
				disabled={saving}
				onfile={(file) => void choosePicture(file)}
			/>
			<Button variant="outline" disabled={saving} onclick={() => (libraryOpen = true)}>
				<ThemeIcon role="media" class="size-4" />{m.media_picker_library()}
			</Button>
		</div>

		{#if frameOnly.length > 0}
			<p class="text-xs text-muted-foreground">
				{m.compose_cover_frame_only({ platform: names(frameOnly) })}
			</p>
		{/if}
		{#if error}<InlineNotice tone="error" size="compact" message={error} />{/if}

		<Dialog.Footer>
			{#if before}
				<Button variant="ghost" class="sm:me-auto" disabled={saving} onclick={() => save(true)}
					>{m.common_reset()}</Button
				>
			{/if}
			<Button variant="outline" disabled={saving} onclick={() => (cover.editing = null)}
				>{m.common_cancel()}</Button
			>
			<Button disabled={saving || !changed} aria-busy={saving} onclick={() => save()}>
				{#if saving}<ProtectedIcon
						icon="loading"
						class="animate-spin motion-reduce:animate-none"
					/>{/if}
				{m.common_save()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

{#if libraryOpen}
	<MediaPicker
		bind:open={libraryOpen}
		{workspaceId}
		accept={['image/*']}
		maxSelection={1}
		multiple={false}
		allowUpload={false}
		onConfirm={(ids) => void chooseFromLibrary(ids)}
	/>
{/if}
