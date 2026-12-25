<script lang="ts">
	// The networks themselves, in the page: fewer and calmer while a workspace
	// has no channel, else all of them. The sign-in flow loads with them.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { announceConnected } from './connected.ts';
	import NetworkTilesPending from './network-tiles-pending.svelte';

	let { firstChannel = false }: { firstChannel?: boolean } = $props();
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const load = () => import('./connect-networks.svelte');
	let networks = $state.raw(load());
</script>

{#await networks}
	<NetworkTilesPending />
{:then { default: ConnectNetworks }}
	<ConnectNetworks
		{firstChannel}
		onConnected={(accountIDs) => void announceConnected(accountIDs, workspaceId)}
	/>
{:catch}
	<InlineNotice tone="error" message={m.postmovo_channels_load_failed()}>
		{#snippet actions()}
			<Button variant="outline" onclick={() => (networks = load())}>
				{m.common_retry()}
			</Button>
		{/snippet}
	</InlineNotice>
{/await}
