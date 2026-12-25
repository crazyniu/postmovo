<script lang="ts">
	// A sentence with one link in it. The texts mark its words with square brackets:
	// "Full descriptions in the [tool reference]."
	let { text, href }: { text: string; href: string } = $props();
	const parts = $derived(/^(.*?)\[(.+?)\](.*)$/su.exec(text));
</script>

{#if parts}{parts[1]}<a {href}>{parts[2]}</a>{parts[3]}{:else}{text}{/if}
