<script lang="ts">
	import { Badge } from '@openpost/ui/components/badge';
	import { m } from '#lib/paraglide/messages.js';
	import type { ConnectionStatus } from './connections.ts';

	let { status }: { status: ConnectionStatus } = $props();
</script>

{#if status === 'reconnect'}
	<Badge tone="warning" data-testid="connection-needs-reconnect"
		>{m.postmovo_connections_needs_reconnect()}</Badge
	>
{:else if status === 'paused'}
	<Badge>{m.postmovo_queue_paused_chip()}</Badge>
{:else}
	<Badge tone="success">{m.postmovo_tools_connected()}</Badge>
{/if}
