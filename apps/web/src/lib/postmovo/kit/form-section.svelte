<script lang="ts">
	// A part of a form: its name over what is filled in.
	import type { Snippet } from 'svelte';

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

<section data-slot="form-section" aria-labelledby={id} data-testid={testId}>
	<div data-slot="form-section-label">
		<h3 {id}>{label}{note ? ` ${note}` : ''}</h3>
		{@render aside?.()}
	</div>
	{@render children()}
</section>
