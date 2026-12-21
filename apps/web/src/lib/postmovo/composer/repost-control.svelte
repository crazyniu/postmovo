<script lang="ts">
	// PostMovo fork: a post's repost rules belong to Automations. People that
	// area is hidden from don't see them, and the sheet doesn't ask the server
	// for rules it would refuse.
	import type { ComponentProps } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import ComposerRepostControl from '#lib/components/composer-repost-control.svelte';
	import { featureVisibilityQueryOptions } from '../shell.ts';

	let { value = $bindable(), ...props }: ComponentProps<typeof ComposerRepostControl> = $props();

	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const shown = $derived(
		visibility.isSuccess && !(visibility.data.hidden ?? []).includes('automations')
	);
</script>

{#if shown}
	<ComposerRepostControl bind:value {...props} />
{/if}
