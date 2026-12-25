<script lang="ts">
	// PostMovo fork: the app's one connect dialog, loaded the first time it opens.
	import type { Component } from 'svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { connectDialog } from './connect-dialog.svelte.ts';
	import { announceConnected } from './connected.ts';

	type DialogProps = {
		open?: boolean;
		reconnecting?: SocialAccount;
		starting?: string;
		onConnected: (accountIDs: string[]) => void;
	};
	let ConnectDialog = $state.raw<Component<DialogProps, object, 'open'>>();

	$effect(() => {
		if (!connectDialog.open || ConnectDialog) return;
		import('#lib/components/compose/composer-connect-dialog.svelte').then(
			(module) => (ConnectDialog = module.default),
			() => {
				connectDialog.open = false;
				showToast(m.accounts_connect_failed(), 'error');
			}
		);
	});
</script>

{#if ConnectDialog}
	<ConnectDialog
		bind:open={connectDialog.open}
		reconnecting={connectDialog.account}
		starting={connectDialog.network}
		onConnected={(accountIDs) =>
			void announceConnected(accountIDs, workspaceCtx.currentWorkspace?.id ?? '')}
	/>
{/if}
