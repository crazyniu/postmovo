<script lang="ts">
	// The entries of a split view. The arrow keys go through them and open each.
	import type { Snippet } from 'svelte';

	let { children, testId }: { children: Snippet; testId?: string } = $props();
	let list: HTMLUListElement;

	function onkeydown(event: KeyboardEvent) {
		if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
		const rows = [...list.querySelectorAll<HTMLButtonElement>('button[data-slot="pane-row"]')];
		const at = rows.findIndex((row) => row === document.activeElement);
		const next = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: rows.length - 1 }[event.key];
		if (at < 0 || next === undefined) return;
		event.preventDefault();
		rows[next]?.focus();
		rows[next]?.click();
	}
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<ul bind:this={list} {onkeydown} data-testid={testId}>{@render children()}</ul>
