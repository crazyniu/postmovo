<script lang="ts">
	// Connects an account without leaving the page or the composer. Credential
	// providers finish in place and hand back the new account IDs; OAuth providers
	// leave for the provider, and the draft (`draftId`) opens again on return.
	import * as Drawer from '@openpost/ui/components/drawer';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import ConnectNetworks from '#lib/postmovo/channels/connect-networks.svelte';
	import RequestChannel from '#lib/postmovo/channels/request-channel.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(false),
		onConnected,
		reconnecting,
		starting = '',
		draftId = ''
	}: {
		open?: boolean;
		onConnected: (accountIDs: string[]) => void;
		/** Signs this account in again at once instead of connecting another one. */
		reconnecting?: SocialAccount;
		/** The network whose sign-in opens at once, over the others. */
		starting?: string;
		draftId?: string;
	} = $props();

	// The network's sign-in opens once this drawer has taken focus; opened any
	// earlier, the drawer's own focus would close it again.
	let focused = $state(false);
	$effect(() => {
		if (!open) focused = false;
	});
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="composer-connect-dialog" onOpenAutoFocus={() => (focused = true)}>
		<Drawer.Header
			title={reconnecting
				? m.postmovo_reconnect_network({ network: destinationAccountLabel(reconnecting) })
				: m.postmovo_connections_new()}
		/>
		<Drawer.Body>
			{#if focused || !(reconnecting || starting)}
				<ConnectNetworks
					{reconnecting}
					{starting}
					{draftId}
					onCancel={() => (open = false)}
					onConnected={(accountIDs) => {
						open = false;
						onConnected(accountIDs);
					}}
				/>
			{/if}
			{#if !reconnecting}<RequestChannel />{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
