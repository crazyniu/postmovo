<script lang="ts">
	// How fresh the numbers are, and a button that asks the networks now.
	import { analyticsQueryKeys } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryClient } from '#lib/query/client.ts';
	import { formatActivityTime, formatFullTimestamp } from '#lib/relative-time.ts';
	import { showToast } from '#lib/toast.ts';

	let {
		workspaceId,
		overview,
		canRefresh
	}: {
		workspaceId: string;
		overview: components['schemas']['Overview'];
		canRefresh: boolean;
	} = $props();

	const next = $derived(
		(overview.accounts ?? [])
			.flatMap((account) => account.next_sync_at ?? [])
			.filter((at) => Date.parse(at) > Date.now())
			.sort()[0]
	);
	const updated = $derived(overview.last_synced_at);

	let refreshing = $state(false);
	async function refresh() {
		if (refreshing) return;
		refreshing = true;
		try {
			const { data, error } = await client.POST('/analytics/refresh', {
				body: { workspace_id: workspaceId }
			});
			if (error || !data) throw error ?? new Error(m.analytics_refresh_failed());
			void queryClient.invalidateQueries({ queryKey: analyticsQueryKeys.all(workspaceId) });
			showToast(m.analytics_refresh_queued({ count: data.queued }), 'success');
		} catch (error) {
			showToast(toUserMessage(error, m.analytics_refresh_failed()), 'error');
		} finally {
			refreshing = false;
		}
	}
</script>

<span class="flex min-w-0 items-center gap-2 text-muted-foreground">
	{#if updated}
		<time class="truncate" datetime={updated} title={formatFullTimestamp(updated)}
			>{m.links_updated({ time: formatActivityTime(updated) })}</time
		>
	{/if}
	{#if next}
		<time class="truncate" datetime={next} title={formatFullTimestamp(next)}
			>{m.postmovo_analytics_next_update({ time: formatActivityTime(next) })}</time
		>
	{/if}
	{#if canRefresh}
		<Button
			variant="ghost"
			size="icon"
			aria-label={m.common_refresh()}
			title={m.common_refresh()}
			aria-disabled={refreshing}
			onclick={() => void refresh()}
		>
			<ThemeIcon role="refresh" class={['size-4', refreshing && 'animate-spin']} />
		</Button>
	{/if}
</span>
