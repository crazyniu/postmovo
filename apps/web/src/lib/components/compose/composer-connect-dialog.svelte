<script lang="ts">
	// Connects an account without leaving the page or the composer. Credential
	// providers finish in place and hand back the new account IDs; OAuth providers
	// leave for the provider, and the draft (`draftId`) opens again on return.
	import * as Dialog from '@openpost/ui/components/dialog';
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

	// PostMovo fork: the plans take this dialog's place; they would open behind it.
	$effect(() => {
		if (planDialog.open) open = false;
	});

	// The network's sign-in opens once this dialog has taken focus; opened any
	// earlier, the dialog's own focus would close it again.
	let focused = $state(false);
	$effect(() => {
		if (!open) focused = false;
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-3xl"
		data-testid="composer-connect-dialog"
		onOpenAutoFocus={() => (focused = true)}
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_connect_new_channel()}</Dialog.Title>
		</Dialog.Header>
		<ConnectNetworks
			platform={focused ? platform : ''}
			{draftId}
			onConnected={(accountIDs) => {
				open = false;
				onConnected(accountIDs);
			}}
		/>
		<RequestChannel />
	</Dialog.Content>
</Dialog.Root>
