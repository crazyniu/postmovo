<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Field from '@openpost/ui/components/field';
	import FieldFeedback from '#lib/components/field-feedback.svelte';
	import { m } from '#lib/paraglide/messages.js';

	export interface FormFieldSlotArgs {
		id: string;
		describedBy: string | undefined;
		invalid: true | undefined;
	}

	interface Props {
		id: string;
		label: string;
		error?: string;
		touched?: boolean;
		required?: boolean;
		description?: string;
		class?: string;
		children: Snippet<[FormFieldSlotArgs]>;
	}

	let {
		id,
		label,
		error = '',
		touched = false,
		required = false,
		description,
		class: className = '',
		children
	}: Props = $props();

	const errorVisible = $derived(Boolean(touched && error));
	const feedbackId = $derived(`${id}-error`);
	const descriptionId = $derived(description ? `${id}-description` : undefined);
	const describedBy = $derived(
		[descriptionId, errorVisible ? feedbackId : undefined].filter(Boolean).join(' ') || undefined
	);
	const invalid = $derived<true | undefined>(errorVisible ? true : undefined);
</script>

<Field.Root class={className} data-invalid={invalid}>
	<Field.Label for={id}>
		{label}{#if required}
			<span class="text-destructive" aria-hidden="true">*</span><span class="sr-only">
				{m.common_this_field_is_required()}</span
			>
		{/if}
	</Field.Label>
	{@render children({ id, describedBy, invalid })}
	{#if description}
		<Field.Description id={descriptionId}>{description}</Field.Description>
	{/if}
	<FieldFeedback id={feedbackId} {error} {touched} />
</Field.Root>
