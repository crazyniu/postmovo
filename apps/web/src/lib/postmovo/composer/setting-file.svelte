<script lang="ts">
	// PostMovo fork: a network setting that takes a file, such as captions: a
	// button to choose it, then its name with a way to change or drop it.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import FileUploadButton from '#lib/components/file-upload-button.svelte';
	import TruncatedText from '#lib/components/truncated-text.svelte';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		id: string;
		label: string;
		/** The stored file's id. */
		value: string;
		/** Says that a file from before is there; its name is not known. */
		added: string;
		accept: string;
		onChoose: (file: File) => void | Promise<void>;
		onRemove: () => void;
	}

	let { id, label, value, added, accept, onChoose, onRemove }: Props = $props();

	let name = $state('');
	let uploading = $state(false);
	let failed = $state(false);
	const action = $derived(
		uploading ? m.common_uploading() : value ? m.common_replace() : m.common_upload()
	);

	async function choose(file: File) {
		uploading = true;
		failed = false;
		try {
			await onChoose(file);
			name = file.name;
		} catch {
			failed = true;
		} finally {
			uploading = false;
		}
	}
</script>

<div class="mt-1 flex min-h-[var(--theme-control-height)] items-center gap-2">
	{#if value && !uploading}
		<TruncatedText as="p" text={name || added} class="min-w-0 text-sm" />
	{/if}
	<FileUploadButton
		{id}
		label={action}
		ariaLabel="{action}: {label}"
		{accept}
		busy={uploading}
		onfile={(file) => void choose(file)}
	/>
	{#if value && !uploading}
		<Button
			variant="ghost"
			size="icon"
			class="text-muted-foreground"
			aria-label="{m.common_remove()}: {label}"
			onclick={onRemove}><ThemeIcon role="close" class="size-4" /></Button
		>
	{/if}
</div>
{#if failed}
	<p class="mt-1 text-xs text-destructive" role="alert">
		{m.compose_destination_file_upload_failed()}
	</p>
{/if}
