<script lang="ts">
	// One setting: what it is at the start, its control at the end.
	import type { Snippet } from 'svelte';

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
	<div data-slot="setting-line">
		{@render lead?.()}
		<div data-slot="setting-text">
			<div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
				{#if controlId}
					<label id={labelId} for={controlId} class="min-w-0 font-medium break-words">{label}</label
					>
				{:else}
					<p id={labelId} class="min-w-0 font-medium break-words">{label}</p>
				{/if}
				{@render badge?.()}
			</div>
			{#if description}
				<p id={descriptionId} class="break-words text-muted-foreground">{description}</p>
			{/if}
			{@render about?.()}
		</div>
		{#if children}<div data-slot="setting-control">{@render children()}</div>{/if}
	</div>
	{@render below?.()}
</div>
