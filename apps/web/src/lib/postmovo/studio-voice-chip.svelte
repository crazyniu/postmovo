<script lang="ts">
	// PostMovo fork: the composer's voice chip belongs to Studio. People the
	// Studio area is hidden from don't see it, and it doesn't ask the server for
	// voice profiles it would refuse.
	import type { ComponentProps } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import ComposerVoiceChip from '#lib/components/compose/composer-voice-chip.svelte';
	import { featureVisibilityQueryOptions } from './shell.ts';

	let { voiceName = $bindable(''), ...props }: ComponentProps<typeof ComposerVoiceChip> = $props();

	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const studioShown = $derived(
		visibility.isSuccess && !(visibility.data.hidden ?? []).includes('studio')
	);
</script>

{#if studioShown}
	<ComposerVoiceChip bind:voiceName {...props} />
{/if}
