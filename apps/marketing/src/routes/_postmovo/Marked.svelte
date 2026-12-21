<script lang="ts">
	// A heading with its key words set apart. The texts mark them with square brackets:
	// "Schedule and publish your social media [from one place]". Latin scripts get the accent
	// serif in italics, every script gets the gradient (`.pm-em` in site.css). A text without
	// brackets is written as it is.
	let { text }: { text: string } = $props();
	const parts = $derived(/^(.*?)\[(.+?)\](.*)$/su.exec(text));
</script>

{#if parts}{parts[1]}<em class="pm-em">{parts[2]}</em>{parts[3]}{:else}{text}{/if}
