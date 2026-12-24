<script lang="ts">
	// One fact in a panel: an icon, what it is, and its value.
	import type { Snippet } from 'svelte';
	import type { ThemeIconRole } from '../../themes/contracts.js';
	import { ThemeIcon } from '../../themes/icons/index.js';

	let {
		icon,
		label,
		children
	}: { icon?: ThemeIconRole; label: string; children: Snippet } = $props();
</script>

<div data-slot="panel-row">
	<span data-slot="panel-row-label">
		{#if icon}<ThemeIcon role={icon} class="size-3.5" />{/if}{label}
	</span>
	<span class="min-w-0 break-words">{@render children()}</span>
</div>
