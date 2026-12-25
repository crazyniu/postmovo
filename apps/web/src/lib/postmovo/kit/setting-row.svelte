<script lang="ts">
	// One setting: what it is at the start, its control at the end.
	import type { Snippet } from 'svelte';
	import * as Field from '@openpost/ui/components/field';

	let {
		label,
		labelId,
		for: controlId,
		description = '',
		descriptionId,
		lead,
		badge,
		about,
		children,
		below,
		testId
	}: {
		label: string;
		/** For a control that is named by the label. */
		labelId?: string;
		/** The field the label belongs to. */
		for?: string;
		description?: string;
		descriptionId?: string;
		/** A picture or an icon before the label. */
		lead?: Snippet;
		/** Beside the label. */
		badge?: Snippet;
		/** Under the label when it is more than one text. */
		about?: Snippet;
		/** The control. */
		children?: Snippet;
		/** Under the line, over the whole width. */
		below?: Snippet;
		testId?: string;
	} = $props();
</script>

<div data-slot="setting-row" data-testid={testId}>
	<Field.Root orientation="horizontal" data-slot="setting-line">
		{@render lead?.()}
		<Field.Content data-slot="setting-text">
			<div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
				{#if controlId}
					<Field.Label id={labelId} for={controlId} class="min-w-0 break-words"
						><bdi>{label}</bdi></Field.Label
					>
				{:else}
					<Field.Title id={labelId} class="min-w-0 break-words"><bdi>{label}</bdi></Field.Title>
				{/if}
				{@render badge?.()}
			</div>
			{#if description}
				<Field.Description id={descriptionId} class="break-words">{description}</Field.Description>
			{/if}
			{@render about?.()}
		</Field.Content>
		{#if children}<div data-slot="setting-control">{@render children()}</div>{/if}
	</Field.Root>
	{@render below?.()}
</div>
