<script lang="ts">
	import { page } from '$app/state';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import LinksPage from '#lib/tracked-links/links-page.svelte';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
</script>

<!-- Search, selections and open drawers belong to one Workspace. The id opens a link's
     drawer, and "clicks" the report about all of them. -->
{#key workspaceId}
	<LinksPage {workspaceId} opened={page.params.id ?? ''} />
{/key}
