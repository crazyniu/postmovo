<script lang="ts">
	import type { Snippet } from 'svelte';

	let { number, title, children }: { number: number; title: string; children: Snippet } = $props();
</script>

<li data-slot="step">
	<span data-slot="step-number" aria-hidden="true">{number}</span>
	<h2 class="font-medium">{title}</h2>
	<div data-slot="step-body">{@render children()}</div>
</li>
