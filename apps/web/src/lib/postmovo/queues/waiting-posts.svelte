<script lang="ts">
	// What the queues send next: the first waiting posts of the channels above,
	// and the way to the rest of them.
	import { createInfiniteQuery } from '@tanstack/svelte-query';
	import { activityPublicationsInfiniteQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { buttonVariants } from '@openpost/ui/components/button';
	import { goto } from '$app/navigation';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import CellButton from '../kit/cell-button.svelte';
	import DataTable from '../kit/data-table.svelte';
	import ListHeading from '../kit/list-heading.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { loadWholeQueue } from '../publish/api.ts';
	import { channelSelectionParams } from '../publish/channel-filter.ts';
	import type { PostDates } from '../publish/post-dates.ts';
	import PostNetworks from '../publish/post-networks.svelte';
	import { postRow } from '../publish/post-row.ts';
	import { excerptText, sharedTitle } from '../publish/post-title.ts';
	import { sortPosts, type PostRow } from '../publish/post-views.ts';
	import type { Publication } from '../publish/queue.ts';

	let {
		workspaceId,
		accounts,
		shown,
		paused,
		dates
	}: {
		workspaceId: string;
		accounts: readonly SocialAccount[];
		/** The channels whose posts are listed. */
		shown: readonly SocialAccount[];
		paused: ReadonlySet<string>;
		dates: PostDates;
	} = $props();

	type Row = PostRow<Publication>;
	const most = 10;
	const uid = $props.id();

	const waiting = createInfiniteQuery(() =>
		activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, 'scheduled', { limit: 100 })
	);
	$effect(() => loadWholeQueue(waiting));

	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const shownIds = $derived(new Set(shown.map((account) => account.id)));
	// Each post as these channels' queues hold it: only what waits there, so its
	// time, marks and place in the list are theirs. The post itself can have
	// failed on another channel.
	const posts = $derived.by(() => {
		const all = (waiting.data?.pages ?? []).flatMap((page) => page.items);
		return sortPosts(
			all.flatMap((post) => {
				const renditions = (post.renditions ?? []).filter(
					(item) => item.status === 'scheduled' && shownIds.has(item.social_account_id)
				);
				return renditions.length ? [{ ...post, status: 'scheduled', renditions }] : [];
			}),
			'oldest'
		);
	});
	const rows = $derived(posts.slice(0, most).map((post) => postRow(post, { accountByID, paused })));
	const everyHref = $derived.by(() => {
		const query = new URLSearchParams({ status: 'scheduled', sort: 'oldest' });
		const picked = channelSelectionParams([...shownIds], [...accountByID.keys()]);
		for (const [name, value] of Object.entries(picked)) if (value) query.set(name, value);
		return resolveAppPath(`/publications?${query}`);
	});

	const textOf = (row: Row) =>
		sharedTitle(row.publication) || excerptText(row.publication) || m.common_untitled_post();
	const open = (row: Row) =>
		void goto(resolveAppPath(`/publications?open=${encodeURIComponent(row.publication.id)}`));
	const columns: TableColumn<Row>[] = [
		{
			id: 'content',
			label: m.settings_instance_content(),
			cell: content,
			fill: true,
			min: '18rem'
		},
		{ id: 'platforms', label: m.calendar_platform_filter(), cell: platforms },
		{ id: 'date', label: m.workflows_date_only(), text: (row) => dates.moment(row.at) || '–' }
	];
</script>

{#snippet content(row: Row)}
	<span class="flex items-center gap-2">
		<CellButton class="min-w-0 flex-1 truncate" onclick={() => open(row)}>
			<span dir="auto">{textOf(row)}</span>
		</CellButton>
		{#if row.warning}<Badge variant="warning">{row.warning}</Badge>{/if}
	</span>
{/snippet}
{#snippet platforms(row: Row)}<PostNetworks channels={row.channels} />{/snippet}

{#if rows.length}
	<section data-slot="page-stack" aria-labelledby={uid}>
		<ListHeading id={uid} title={m.postmovo_queues_waiting()}>
			{#if posts.length > most}
				<a href={everyHref} class={buttonVariants({ variant: 'outline' })}
					>{m.scratchpad_more_day({ count: posts.length - most })}</a
				>
			{/if}
		</ListHeading>
		<DataTable
			label={m.postmovo_queues_waiting()}
			{rows}
			{columns}
			rowId={(row) => row.publication.id}
			rowName={textOf}
			onopen={open}
			density="compact"
			testId="queues-waiting"
			rowTestId="queues-waiting-post"
		/>
	</section>
{/if}
