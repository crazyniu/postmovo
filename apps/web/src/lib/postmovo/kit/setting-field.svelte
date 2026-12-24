<script lang="ts">
	// A setting that is one line of text, with a Save of its own.
	import type { Snippet } from 'svelte';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import FieldFeedback from '#lib/components/field-feedback.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import SettingRow from './setting-row.svelte';

	let {
		id,
		label,
		description = '',
		value,
		prefix = '',
		maxlength,
		placeholder,
		autocomplete,
		disabled = false,
		problem = () => '',
		onsave,
		saveFailed = m.settings_action_failed(),
		about
	}: {
		id: string;
		label: string;
		description?: string;
		/** What is saved now. */
		value: string;
		/** Stands in the field before the text. */
		prefix?: string;
		maxlength?: number;
		placeholder?: string;
		autocomplete?: HTMLInputAttributes['autocomplete'];
		disabled?: boolean;
		/** Why a text can't be saved. */
		problem?: (text: string) => string;
		/** A thrown error is shown under the field. */
		onsave: (text: string) => Promise<void>;
		saveFailed?: string;
		about?: Snippet;
	} = $props();

	let draft = $derived(value);
	let busy = $state(false);
	let failure = $state('');
	const dirty = $derived(draft !== value);
	const refusal = $derived(dirty ? problem(draft) : '');
	const shownProblem = $derived(refusal || failure);

	const unsavedChanges = getOptionalUnsavedChanges();
	$effect(() => {
		unsavedChanges?.set(id, dirty, m.settings_unsaved_changes(), {
			onDiscard: () => (draft = value)
		});
		return () => unsavedChanges?.clear(id);
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !dirty || refusal) return;
		busy = true;
		failure = '';
		try {
			await onsave(draft);
		} catch (cause) {
			failure = toUserMessage(cause, saveFailed);
		} finally {
			busy = false;
		}
	}
</script>

<SettingRow {label} for={id} {description} descriptionId={`${id}-description`} {about}>
	<form class="flex w-80 max-w-full gap-2" novalidate onsubmit={save}>
		<div class="relative min-w-0 flex-1">
			{#if prefix}
				<span
					class="pointer-events-none absolute inset-y-0 start-2.5 flex items-center text-muted-foreground"
					aria-hidden="true">{prefix}</span
				>
			{/if}
			<Input
				{id}
				class={prefix ? 'ps-7' : undefined}
				{maxlength}
				{placeholder}
				{autocomplete}
				{disabled}
				aria-invalid={shownProblem ? true : undefined}
				aria-describedby={shownProblem
					? `${id}-problem`
					: description
						? `${id}-description`
						: undefined}
				bind:value={draft}
			/>
		</div>
		{#if !disabled}
			<Button type="submit" variant="outline" disabled={busy || !dirty || Boolean(refusal)}
				>{busy ? m.common_saving() : m.common_save()}</Button
			>
		{/if}
	</form>
	{#snippet below()}
		{#if shownProblem}
			<div class="flex justify-end">
				<div class="w-80 max-w-full">
					<FieldFeedback id={`${id}-problem`} error={shownProblem} touched />
				</div>
			</div>
		{/if}
	{/snippet}
</SettingRow>
