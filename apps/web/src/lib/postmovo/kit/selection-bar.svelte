<script lang="ts">
	// Stands in for the toolbar while rows are chosen: how many, and what can be
	// done with all of them.
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { m } from '#lib/paraglide/messages.js';
	import type { Snippet } from 'svelte';

	let { count, onclear, children }: { count: number; onclear: () => void; children?: Snippet } =
		$props();
</script>

<Toolbar.Root role="toolbar" aria-label={m.common_selected({ count })}>
	<Toolbar.Fill><p aria-live="polite">{m.common_selected({ count })}</p></Toolbar.Fill>
	{@render children?.()}
	<Button variant="ghost" onclick={onclear}>{m.video_editor_media_clear_selection()}</Button>
</Toolbar.Root>
