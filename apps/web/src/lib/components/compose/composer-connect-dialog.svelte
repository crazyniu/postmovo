<script lang="ts">
	// Connects an account without leaving the page or the composer. Credential
	// providers finish in place and hand back the new account IDs; OAuth providers
	// leave for the provider, and the draft (`draftId`) opens again on return.
	import * as Drawer from '@openpost/ui/components/drawer';
	import ConnectNetworks from '#lib/postmovo/channels/connect-networks.svelte';
	import RequestChannel from '#lib/postmovo/channels/request-channel.svelte';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(false),
		onConnected,
		platform = '',
		draftId = ''
	}: {
		open?: boolean;
		onConnected: (accountIDs: string[]) => void;
		/** Starts connecting this platform at once, to refresh a channel's connection. */
		platform?: string;
		draftId?: string;
	} = $props();

	// PostMovo fork: the plans take this drawer's place; they would open behind it.
	$effect(() => {
		if (planDialog.open) open = false;
	});

	// The network's sign-in opens once this drawer has taken focus; opened any
	// earlier, the drawer's own focus would close it again.
	let focused = $state(false);
	$effect(() => {
		if (!open) focused = false;
	});
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="composer-connect-dialog" onOpenAutoFocus={() => (focused = true)}>
		<Drawer.Header title={m.postmovo_connections_new()} />
		<Drawer.Body>
			<ConnectNetworks
				platform={focused ? platform : ''}
				{draftId}
				onConnected={(accountIDs) => {
					open = false;
					onConnected(accountIDs);
				}}
			/>
			<RequestChannel />
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
