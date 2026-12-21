<script lang="ts">
	// PostMovo fork: the composer's Ideas button writes with AI. It shows only
	// where the server can write, so a customer never opens a setup notice.
	import type { ComponentProps } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import ComposerAIActionButton from '#lib/components/composer-ai-action-button.svelte';
	import { publicationBuilderConfigQuery } from '#lib/query/publication-builds.ts';

	let props: ComponentProps<typeof ComposerAIActionButton> = $props();

	const config = createQuery(() => publicationBuilderConfigQuery());
</script>

{#if config.data?.available}
	<ComposerAIActionButton {...props} />
{/if}
