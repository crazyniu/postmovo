<script lang="ts">
	// PostMovo fork: somebody comes back from a network's own sign-in. The new
	// channel is announced by name on whichever page they land, and the draft the
	// sign-in started from opens again with the channel added.
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { announceConnected } from './connected.ts';
	import { joinGroup, takeConnectGroup } from './connect-group.ts';
	import { takeConnectDraft } from './connect-draft.ts';
	import { readConnectionArrival, type ConnectionArrival } from './connection-arrival.ts';

	$effect(() => {
		const arrival = readConnectionArrival(page.url);
		if (arrival) untrack(() => void arrive(arrival));
	});

	async function arrive({ workspaceId, channelIds, cleanHref }: ConnectionArrival) {
		await goto(resolveAppPath(cleanHref), { replace: true, reset: false });
		if (workspaceId && workspaceCtx.currentWorkspace?.id !== workspaceId) {
			await workspaceCtx.initialize(workspaceId);
		}
		const workspace = workspaceCtx.currentWorkspace;
		if (!workspace || workspace.id !== workspaceId) return;
		void joinGroup(workspaceId, takeConnectGroup(), channelIds);
		const draft = workspace.can_edit ? takeConnectDraft() : '';
		void announceConnected(channelIds, workspaceId, { postWaits: draft !== '' });
		if (!draft) return;
		const accounts = new URLSearchParams({ account_ids: channelIds.join(',') });
		await openComposerDialog(
			resolveAppPath(`/publications/${encodeURIComponent(draft)}?${accounts}`)
		);
	}
</script>
