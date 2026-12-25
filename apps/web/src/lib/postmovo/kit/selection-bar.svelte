<script lang="ts">
	// Stands in for the toolbar while rows are chosen: how many, a way to choose
	// more, and what can be done with all of them.
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { m } from '#lib/paraglide/messages.js';
	import type { Snippet } from 'svelte';

	let {
		count,
		onclear,
		more,
		children
	}: { count: number; onclear: () => void; more?: Snippet; children?: Snippet } = $props();
</script>

<Toolbar.Root role="toolbar" aria-label={m.common_selected({ count })}>
	<Toolbar.Fill>
		<div class="flex flex-wrap items-center gap-2.5">
			<p aria-live="polite">{m.common_selected({ count })}</p>
			{@render more?.()}
		</div>
	</Toolbar.Fill>
	<Button variant="outline" onclick={onclear}>{m.common_cancel()}</Button>
	{@render children?.()}
</Toolbar.Root>
