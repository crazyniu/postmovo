<script lang="ts">
	// Connects an account without leaving the page or the composer. Credential
	// providers finish in place and hand back the new account IDs; OAuth providers
	// leave for the provider, and the draft (`draftId`) opens again on return.
	import { createQuery } from '@tanstack/svelte-query';
	import * as Drawer from '@openpost/ui/components/drawer';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import { channelGroupsQueryOptions } from '#lib/postmovo/channel-groups/api.ts';
	import ConnectNetworks from '#lib/postmovo/channels/connect-networks.svelte';
	import RequestChannel from '#lib/postmovo/channels/request-channel.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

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

	// The group the new channels join, for whoever may change groups.
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const groups = createQuery(() => ({
		...channelGroupsQueryOptions(workspace?.id ?? ''),
		enabled: open && !reconnecting && workspace?.can_edit === true
	}));
	const groupOptions = $derived([
		{ value: '', label: m.common_none() },
		...(groups.data ?? []).map((group) => ({ value: group.id, label: group.name }))
	]);
	let picked = $state('');
	const groupId = $derived(
		!reconnecting && groups.data?.some((group) => group.id === picked) ? picked : ''
	);
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="composer-connect-dialog" onOpenAutoFocus={() => (focused = true)}>
		<Drawer.Header
			title={reconnecting
				? m.postmovo_reconnect_network({ network: destinationAccountLabel(reconnecting) })
				: m.postmovo_connections_new()}
		/>
		<Drawer.Body>
			{#if !reconnecting && workspace?.can_edit && groups.data?.length}
				<FormField id="connect-group" label={m.postmovo_connections_add_to_group()}>
					{#snippet children({ id })}
						<AppSelect
							{id}
							bind:value={() => groupId, (value) => (picked = value)}
							options={groupOptions}
						/>
					{/snippet}
				</FormField>
			{/if}
			{#if focused || !(reconnecting || starting)}
				<ConnectNetworks
					{reconnecting}
					{starting}
					{draftId}
					{groupId}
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
