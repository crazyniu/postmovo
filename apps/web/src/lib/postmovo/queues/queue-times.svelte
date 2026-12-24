<script lang="ts">
	// How many posting times an account has in a week: its own, or the
	// workspace's while it has none. Without either, the server uses its own.
	import { createQuery } from '@tanstack/svelte-query';
	import { m } from '#lib/paraglide/messages.js';
	import { channelSlotsQueryOptions, workspaceSlotsQueryOptions } from '../channels/api.ts';

	let { workspaceId, accountId }: { workspaceId: string; accountId: string } = $props();

	const own = createQuery(() => channelSlotsQueryOptions(workspaceId, accountId));
	const shared = createQuery(() => ({
		...workspaceSlotsQueryOptions(workspaceId),
		enabled: own.data?.length === 0
	}));
	const slots = $derived(own.data?.length ? own.data : shared.data);
	const count = $derived(slots?.filter((slot) => slot.is_active).length);
</script>

{#if slots?.length === 0}
	<span class="text-muted-foreground">{m.postmovo_queues_standard()}</span>
{:else if count === 0}
	<span class="text-muted-foreground">{m.postmovo_queues_none()}</span>
{:else}
	<span class="tabular-nums">{count ?? ''}</span>
{/if}
