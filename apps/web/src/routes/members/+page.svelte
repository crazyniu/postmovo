<script lang="ts">
	import MembersPage from '#lib/postmovo/team/members-page.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
</script>

<!-- An open window and what it shows belong to one workspace. -->
{#key workspaceCtx.currentWorkspace?.id}<MembersPage />{/key}
