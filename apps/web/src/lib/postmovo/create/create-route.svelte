<script lang="ts">
	// What the pages of Create share: they are for people who may write, and a
	// change of workspace starts them afresh.
	import { untrack, type Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	const link = followLinkWorkspace();

	let { title, children }: { title: string; children: Snippet<[workspaceId: string]> } = $props();

	const workspace = $derived(workspaceCtx.currentWorkspace);
	$effect(() => {
		if (!workspace || workspace.can_edit || link.pending) return;
		untrack(() => void goto(resolveAppPath('/publications'), { replaceState: true }));
	});
</script>

<svelte:head>
	<title>{title} - PostMovo</title>
</svelte:head>

{#if workspace?.can_edit}
	{#key `${$auth.user?.id}:${workspace.id}`}
		{@render children(workspace.id)}
	{/key}
{/if}
