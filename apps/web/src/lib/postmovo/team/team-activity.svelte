<script lang="ts">
	// The team's changes, newest first, beside the list of members.
	import { createInfiniteQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { dotted } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime, formatFullTimestamp } from '#lib/relative-time.ts';
	import IconTile from '../kit/icon-tile.svelte';
	import LoadMore from '../kit/load-more.svelte';
	import { accessEventsQueryOptions, accessEventText } from './access-events.ts';

	let { open = $bindable(false), workspaceId }: { open?: boolean; workspaceId: string } = $props();

	const query = createInfiniteQuery(() => accessEventsQueryOptions(workspaceId, open));
	const events = $derived((query.data?.pages ?? []).flatMap((page) => page.events ?? []));
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="team-activity">
		<Drawer.Header title={m.postmovo_team_activity()}>
			{#snippet picture()}<IconTile icon="history" />{/snippet}
		</Drawer.Header>
		<Drawer.Body>
			{#if query.error}
				<InlineNotice
					tone="error"
					message={toUserMessage(query.error, m.postmovo_team_activity_failed())}
				>
					{#snippet actions()}
						<Button variant="outline" onclick={() => query.refetch()}>{m.common_retry()}</Button>
					{/snippet}
				</InlineNotice>
			{:else if query.isPending}
				<Skeleton class="h-40 w-full" />
			{:else if !events.length}
				<p class="text-muted-foreground">{m.postmovo_team_activity_empty()}</p>
			{/if}
			<ul class="grid gap-4">
				{#each events as event (event.id)}
					<li class="grid gap-0.5" data-testid="team-event">
						<span class="break-words">{accessEventText(event)}</span>
						<span class="text-muted-foreground" title={formatFullTimestamp(event.created_at)}>
							{dotted([event.actor_name, formatActivityTime(event.created_at)])}
						</span>
					</li>
				{/each}
			</ul>
			<LoadMore
				more={query.hasNextPage}
				loading={query.isFetchingNextPage}
				onmore={() => void query.fetchNextPage()}
			/>
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
