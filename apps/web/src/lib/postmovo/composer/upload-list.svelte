<script lang="ts">
	// PostMovo fork: the files on their way in a channel's own view, where the
	// preview above already shows their pictures.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ComposerMedia } from '#lib/components/compose/media.svelte.ts';
	import TruncatedText from '#lib/components/truncated-text.svelte';
	import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
	import { m } from '#lib/paraglide/messages.js';
	import UploadProgress from './upload-progress.svelte';

	interface Props {
		uploads: readonly PasteMediaUploadItem[];
		queue: ComposerMedia['pasteMediaUploadQueue'];
	}

	let { uploads, queue }: Props = $props();
</script>

{#if uploads.length > 0}
	<ul class="space-y-3 py-2">
		{#each uploads as upload (upload.id)}
			<li
				class="flex items-start gap-1"
				data-testid="composer-paste-upload"
				data-status={upload.status}
			>
				<div class="min-w-0 flex-1">
					<TruncatedText as="p" text={upload.file.name} class="mb-1 text-sm" />
					<UploadProgress {upload} onRetry={() => queue.retry(upload.id)} />
				</div>
				<Button
					variant="ghost"
					size="icon-sm"
					class="text-muted-foreground"
					aria-label={m.media_upload_remove({ name: upload.file.name })}
					onclick={() => queue.remove(upload.id)}><ThemeIcon role="close" class="size-4" /></Button
				>
			</li>
		{/each}
	</ul>
{/if}
