<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import { Label } from '@openpost/ui/components/label';
	import { Spinner } from '@openpost/ui/components/spinner';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		value: string;
		mediaId: string;
		maxLength?: number;
		captioning?: boolean;
		captionFailed?: boolean;
		canEdit?: boolean;
		saving?: boolean;
		savedValue?: string | null;
		onChange: (value: string) => void;
		onCommit?: () => void;
		onRetryCaption?: () => void;
		onDone?: () => void;
	}

	let {
		value,
		mediaId,
		maxLength,
		captioning = false,
		captionFailed = false,
		canEdit = true,
		saving = false,
		savedValue = null,
		onChange,
		onCommit,
		onRetryCaption,
		onDone
	}: Props = $props();

	const dirty = $derived(value.trim() !== (savedValue ?? ''));
	const fieldId = $derived(`alt-text-${mediaId}`);
	const charCount = $derived(Array.from(value).length);
	const exceedsMaxLength = $derived(Boolean(maxLength) && charCount > (maxLength ?? 0));
</script>

<div class="space-y-1.5">
	<div class="flex items-center justify-between gap-2">
		<Label for={fieldId}>{m.media_alt_text()}</Label>
		{#if maxLength}
			<span
				class={[
					'text-xs tabular-nums',
					exceedsMaxLength ? 'text-destructive' : 'text-muted-foreground'
				]}>{charCount}/{maxLength}</span
			>
		{/if}
	</div>
	<Textarea
		id={fieldId}
		class="min-h-20"
		dir="auto"
		{value}
		aria-invalid={exceedsMaxLength || undefined}
		oninput={(event) => onChange(event.currentTarget.value)}
		placeholder={m.media_alt_placeholder()}
		disabled={!canEdit || saving}
	/>
	{#if captioning}
		<p class="text-muted-foreground" aria-live="polite">{m.compose_alt_text_generating()}</p>
	{:else if captionFailed && onRetryCaption}
		<div class="flex flex-wrap items-center gap-2 text-destructive" aria-live="polite">
			<span>{m.compose_alt_text_generation_failed()}</span>
			<Button variant="link" onclick={onRetryCaption}>{m.common_retry()}</Button>
		</div>
	{/if}
	{#if onCommit && canEdit && dirty}
		<Button variant="outline" onclick={onCommit} disabled={saving}>
			{#if saving}<Spinner />{/if}
			{m.media_save_alt()}
		</Button>
	{:else if onDone}
		<Button variant="outline" onclick={onDone}>{m.common_done()}</Button>
	{/if}
</div>
