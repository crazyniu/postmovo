<script lang="ts">
	// PostMovo fork: the Posts table, as Zernio's list view: one row per post
	// with its channels, date and state, then its numbers from Insights. A
	// number the networks have not reported shows as a dash. A click on a row
	// opens the post's details.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Table from '@openpost/ui/components/table';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { PostNumbers } from './post-numbers.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import type { PostRow } from './post-views.ts';
	import { postText, postVideo, type Publication } from './queue.ts';

	let {
		rows,
		numbersOf,
		formatWhen,
		selected,
		onselect,
		onopen,
		menu
	}: {
		rows: readonly PostRow<Publication>[];
		/** A post's summed numbers, or undefined while they are not read. */
		numbersOf: (publication: Publication) => PostNumbers | undefined;
		formatWhen: (at: string) => string;
		/** Ids of the ticked posts; omit to leave the tick column out. */
		selected?: readonly string[];
		onselect?: (ids: string[]) => void;
		onopen: (publication: Publication) => void;
		menu?: Snippet<[Publication]>;
	} = $props();

	const count = new Intl.NumberFormat(getLocaleTag(), { notation: 'compact' });
	const metrics: { key: keyof PostNumbers; label: () => string }[] = [
		{ key: 'likes', label: m.analytics_likes },
		{ key: 'comments', label: m.common_comments },
		{ key: 'shares', label: m.common_shares },
		{ key: 'saves', label: m.analytics_saves },
		{ key: 'clicks', label: m.common_clicks },
		{ key: 'views', label: m.analytics_views },
		{ key: 'impressions', label: m.analytics_impressions },
		{ key: 'reach', label: m.common_reach }
	];
	const shown = 3;
	const ticks = $derived(selected !== undefined && onselect !== undefined);
	const ids = $derived(rows.map((row) => row.publication.id));
	const picked = $derived(selected ?? []);
	const allPicked = $derived(ids.length > 0 && ids.every((id) => picked.includes(id)));

	function toggle(id: string, on: boolean) {
		onselect?.(on ? [...picked, id] : picked.filter((value) => value !== id));
	}
	function value(numbers: PostNumbers | undefined, key: keyof PostNumbers) {
		const number = numbers?.[key];
		return number === undefined ? '–' : count.format(number);
	}
	const head = 'h-9 text-[11px] font-medium tracking-wide whitespace-nowrap uppercase';
</script>

<div class="overflow-hidden rounded-xl border bg-card" data-testid="posts-table">
	<Table.Root class="min-w-[64rem]">
		<Table.Header>
			<Table.Row class="bg-muted/40 text-muted-foreground hover:bg-muted/40">
				{#if ticks}
					<Table.Head class="w-10 ps-3">
						<Checkbox
							checked={allPicked}
							indeterminate={!allPicked && picked.length > 0}
							onCheckedChange={(on) => onselect?.(on ? ids : [])}
							aria-label={m.common_select_all()}
						/>
					</Table.Head>
				{/if}
				<Table.Head class={head}>{m.settings_instance_content()}</Table.Head>
				<Table.Head class={head}>{m.calendar_platform_filter()}</Table.Head>
				<Table.Head class={head}>{m.workflows_date_only()}</Table.Head>
				<Table.Head class={head}>{m.common_status()}</Table.Head>
				{#each metrics as metric (metric.key)}
					<Table.Head class={[head, 'text-end']}>{metric.label()}</Table.Head>
				{/each}
				{#if menu}<Table.Head class="w-10"
						><span class="sr-only">{m.sidebar_more()}</span></Table.Head
					>{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each rows as row (row.publication.id)}
				{@const publication = row.publication}
				{@const numbers = numbersOf(publication)}
				{@const text = postText(publication) || publication.title || m.common_untitled_post()}
				{@const video = Boolean(postVideo(publication))}
				<Table.Row
					class="cursor-pointer"
					data-state={picked.includes(publication.id) ? 'selected' : undefined}
					onclick={() => onopen(publication)}
					data-testid="posts-table-row"
				>
					{#if ticks}
						<Table.Cell class="ps-3" onclick={(event) => event.stopPropagation()}>
							<Checkbox
								checked={picked.includes(publication.id)}
								onCheckedChange={(on) => toggle(publication.id, on)}
								aria-label={m.batch_select_post()}
							/>
						</Table.Cell>
					{/if}
					<Table.Cell class="max-w-80 min-w-56">
						<button
							type="button"
							class="flex w-full min-w-0 items-center gap-2.5 rounded-sm text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
							onclick={(event) => {
								event.stopPropagation();
								onopen(publication);
							}}
						>
							<span class="relative shrink-0">
								<PostThumbnail {publication} class="block size-9">
									{#snippet fallback()}
										{#if video}<span class="block size-9 rounded-lg border bg-foreground/70"
											></span>{/if}
									{/snippet}
								</PostThumbnail>
								{#if video}
									<span
										class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
										aria-hidden="true"
										><ProtectedIcon icon="play" class="size-3 fill-current" /></span
									>
								{/if}
							</span>
							<span class="min-w-0 flex-1">
								<span dir="auto" class="block truncate text-sm">{text}</span>
								<!-- On a phone the other columns scroll out of sight. -->
								<span class="block truncate text-xs text-muted-foreground sm:hidden"
									>{row.at ? `${row.status} · ${formatWhen(row.at)}` : row.status}</span
								>
								{#if row.error}
									<span class="block truncate text-xs text-destructive">{row.error}</span>
								{:else if row.warning}
									<span class="block truncate text-xs text-warning-foreground">{row.warning}</span>
								{/if}
							</span>
						</button>
					</Table.Cell>
					<Table.Cell>
						<span class="flex items-center -space-x-1.5">
							{#each row.channels.slice(0, shown) as channel (channel.id)}
								<SocialAccountAvatar
									name={channel.name}
									platform={channel.platform}
									avatarUrl={channel.avatarUrl}
									size="sm"
									class="ring-2 ring-card"
								/>
							{/each}
							{#if row.channels.length > shown}
								<span class="ps-3 text-xs text-muted-foreground tabular-nums"
									>+{row.channels.length - shown}</span
								>
							{/if}
						</span>
						<span class="sr-only">{row.channels.map((channel) => channel.name).join(', ')}</span>
					</Table.Cell>
					<Table.Cell class="text-sm whitespace-nowrap text-muted-foreground"
						>{row.at ? formatWhen(row.at) : '–'}</Table.Cell
					>
					<Table.Cell><Badge tone={row.tone}>{row.status}</Badge></Table.Cell>
					{#each metrics as metric (metric.key)}
						<Table.Cell class="text-end text-sm tabular-nums"
							>{value(numbers, metric.key)}</Table.Cell
						>
					{/each}
					{#if menu}
						<Table.Cell class="pe-2" onclick={(event) => event.stopPropagation()}
							>{@render menu(publication)}</Table.Cell
						>
					{/if}
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
