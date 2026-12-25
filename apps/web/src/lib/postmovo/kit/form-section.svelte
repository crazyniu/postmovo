<script lang="ts">
	// A part of a form: its name over what is filled in.
	import type { Snippet } from 'svelte';
	import * as Field from '@openpost/ui/components/field';

	let {
		label,
		note = '',
		aside,
		children,
		testId
	}: {
		label: string;
		/** Quietly after the name, such as "optional". */
		note?: string;
		/** At the end of the name's line. */
		aside?: Snippet;
		children: Snippet;
		testId?: string;
	} = $props();

	const id = $props.id();
</script>

<Field.Root aria-labelledby={id} data-testid={testId}>
	<div class="flex items-center justify-between gap-2">
		<Field.Title {id} role="heading" aria-level={3}
			>{label}{#if note}<span class="font-normal text-muted-foreground">{note}</span
				>{/if}</Field.Title
		>
		{@render aside?.()}
	</div>
	{@render children()}
</Field.Root>
