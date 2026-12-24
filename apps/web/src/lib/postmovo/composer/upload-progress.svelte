<script lang="ts">
	// PostMovo fork: how far one file of a post is, or why it stopped and how to go on.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import ProgressMeter from '#lib/components/progress-meter.svelte';
	import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
	import { isVideoMediaFile } from '#lib/media-input.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { uploadStageLabel } from '#lib/video/stage-label.ts';

	let { upload, onRetry }: { upload: PasteMediaUploadItem; onRetry: () => void } = $props();

	const label = $derived(
		upload.status === 'queued'
			? m.media_upload_ready()
			: uploadStageLabel(upload.stage, isVideoMediaFile(upload.file))
	);
</script>

{#if upload.status === 'failed'}
	<p class="line-clamp-2 text-xs text-destructive" role="alert">
		{upload.error || m.compose_upload_failed()}
	</p>
	<Button variant="outline" size="sm" class="mt-1.5" onclick={onRetry}>
		<ThemeIcon role="refresh" class="size-3.5" />{m.common_retry()}
	</Button>
{:else}
	<p class="flex justify-between gap-2 text-xs text-muted-foreground">
		<span class="min-w-0 truncate" role="status">{label}</span>
		{#if upload.progress !== null}
			<span class="tabular-nums" aria-hidden="true">{Math.round(upload.progress * 100)}%</span>
		{/if}
	</p>
	<ProgressMeter
		class="mt-1.5 h-1"
		fraction={upload.status === 'queued' ? 0 : upload.progress}
		label={`${upload.file.name}: ${label}`}
		phase={upload.stage}
	/>
{/if}
