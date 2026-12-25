<script lang="ts">
	import WebhooksPage from '#lib/postmovo/webhooks/webhooks-page.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
</script>

<!-- An open window and what it shows belong to one workspace. -->
{#key workspaceCtx.currentWorkspace?.id}<WebhooksPage />{/key}
