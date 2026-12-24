<script lang="ts">
	// PostMovo fork: the networks themselves, in the page, while a workspace has
	// no channel. The sign-in flow loads with them.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { announceConnected } from './connected.ts';
	import NetworkTilesPending from './network-tiles-pending.svelte';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const load = () => import('./connect-networks.svelte');
	let networks = $state.raw(load());
</script>

{#await networks}
	<NetworkTilesPending />
{:then { default: ConnectNetworks }}
	<ConnectNetworks
		firstChannel
		onConnected={(accountIDs) => void announceConnected(accountIDs, workspaceId)}
	/>
{:catch}
	<InlineNotice tone="error" message={m.postmovo_channels_load_failed()}>
		{#snippet actions()}
			<Button variant="outline" size="sm" onclick={() => (networks = load())}>
				{m.common_retry()}
			</Button>
		{/snippet}
	</InlineNotice>
{/await}
