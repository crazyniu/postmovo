<script lang="ts">
	import ApiKeysPage from '#lib/postmovo/api/api-keys-page.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
</script>

<!-- An open window and what it shows belong to one workspace. -->
{#key workspaceCtx.currentWorkspace?.id}<ApiKeysPage />{/key}
