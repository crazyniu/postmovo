<script lang="ts">
	// How many posting times an account has in a week, on how many days, and in
	// which time zone: its own, or the workspace's while it has none. Without
	// either, the server uses its own.
	import { createQuery } from '@tanstack/svelte-query';
	import { dayCount, dotted } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		channelSettingsQueryOptions,
		channelSlotsQueryOptions,
		workspaceSlotsQueryOptions
	} from '../channels/api.ts';

	let { workspaceId, accountId }: { workspaceId: string; accountId: string } = $props();

	const own = createQuery(() => channelSlotsQueryOptions(workspaceId, accountId));
	const shared = createQuery(() => ({
		...workspaceSlotsQueryOptions(workspaceId),
		enabled: own.data?.length === 0
	}));
	const slots = $derived(own.data?.length ? own.data : shared.data);
	const active = $derived(slots?.filter((slot) => slot.is_active) ?? []);
	const days = $derived(new Set(active.map((slot) => slot.local_day_of_week)).size);
	const settings = createQuery(() => channelSettingsQueryOptions(workspaceId, accountId));
	const zone = $derived((settings.data?.effective_timezone ?? '').replaceAll('_', ' '));
</script>

{#if slots?.length === 0}
	<span class="text-muted-foreground">{m.postmovo_queues_standard()}</span>
{:else if slots && !active.length}
	<span class="text-muted-foreground">{m.postmovo_queues_none()}</span>
{:else if active.length}
	<span class="tabular-nums">{dotted([active.length, dayCount(days)])}</span>
{/if}
{#if zone}<span class="block text-muted-foreground">{zone}</span>{/if}
