<script lang="ts">
	import ApprovalsPage from '#lib/postmovo/approvals/approvals-page.svelte';
	import { followLinkWorkspace } from '#lib/postmovo/link-workspace.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	// A notice about an approval names its workspace.
	const link = followLinkWorkspace();
	const workspaceId = $derived(link.pending ? '' : (workspaceCtx.currentWorkspace?.id ?? ''));
</script>

{#key workspaceId}
	<ApprovalsPage {workspaceId} />
{/key}
