<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';

	let {
		items,
		open = 0
	}: { items: readonly { question: string; answer: string }[]; open?: number } = $props();
</script>

<div class="pm-faq">
	{#each items as item, index (item.question)}
		<details open={index < open}>
			<summary>{item.question}<Plus aria-hidden="true" /></summary>
			<p>{item.answer}</p>
		</details>
	{/each}
</div>
