<script lang="ts">
	// PostMovo fork: what the composer dialog shows: a new post, or the edit
	// page of a queued or draft post, each reading its URL from the dialog.
	import ComposeShell from '#lib/components/compose-shell.svelte';
	import PublicationPage from '../../../routes/publications/[id]/+page.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import ComposerFrame from './composer-frame.svelte';
	import type { ComposerModalTarget } from './composer-modal.ts';

	let { target }: { target: ComposerModalTarget } = $props();
</script>

{#if target.kind === 'new'}
	<ComposerFrame title={m.common_create_post()}>
		<ComposeShell />
	</ComposerFrame>
{:else}
	<PublicationPage />
{/if}
