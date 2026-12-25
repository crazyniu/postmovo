<!-- Tracked clicks for one published post. Its network numbers stand above. -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Panel } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import ClickReport from './click-report.svelte';
	import { linkReportQuery, type TrackedLinkPlacement } from '#lib/query/tracked-links.ts';
	import { formatClicks, shortLabel } from './format.ts';

	interface Props {
		workspaceId: string;
		publicationId: string;
		/** Whether the published text carried a web address, tracked or not. */
		hasLinks: boolean;
		accountLabel: (accountId: string) => string | undefined;
		/** Starts a new post from this one. Omitted for people who cannot edit. */
		onreuse?: () => void;
		reusing?: boolean;
	}

	let {
		workspaceId,
		publicationId,
		hasLinks,
		accountLabel,
		onreuse,
		reusing = false
	}: Props = $props();

	let days = $state(30);
	const query = createQuery(() => ({
		...linkReportQuery(workspaceId, { publication_id: publicationId, days }),
		placeholderData: (previous) => previous
	}));
	const report = $derived(query.data);
	const placements = $derived(report?.placements ?? []);
	// A link shared only across this post's accounts still counts toward its total.
	// Servers without has_attributable_links fall back to exclusive placements.
	const attributable = $derived(
		Boolean(report?.has_attributable_links) || placements.some((placement) => !placement.shared)
	);
	const networkClicks = $derived((report?.network ?? []).some((item) => item.clicks !== undefined));

	function destination(placement: { account_id: string; platform: string }) {
		return accountLabel(placement.account_id) || getPlatformName(placement.platform);
	}
	const linkPath = (id: string) => resolveAppPath(`/analytics/links/${encodeURIComponent(id)}`);
	const openLink = (id: string) => void goto(linkPath(id));
	function placementURL(placement: TrackedLinkPlacement) {
		const link = report?.links.find((item) => item.id === placement.link_id);
		return link ? shortLabel(link) : '';
	}
</script>

{#if placements.length || (hasLinks && !report && (query.isPending || query.isError))}
	<div data-slot="page-stack">
		<ClickReport
			{report}
			{days}
			ondays={(value) => (days = value)}
			error={query.isError ? query.error : undefined}
			onretry={() => void query.refetch()}
			filename={`post-${publicationId}`}
			attributable={attributable || !report}
			onlink={openLink}
		/>
		{#if placements.length}
			<Panel title={m.compose_ai_context_links()}>
				<ul data-slot="choice-list" data-plain>
					{#each placements as placement, index (`${placement.link_id}:${placement.account_id}:${index}`)}
						<li>
							<a data-slot="choice" href={linkPath(placement.link_id)}>
								<PlatformIcon platform={placement.platform} class="size-5 shrink-0" />
								<span class="min-w-0 flex-1">
									<span class="block truncate font-medium">{destination(placement)}</span>
									<span class="block truncate text-muted-foreground"
										><bdi>{placementURL(placement)}</bdi></span
									>
								</span>
								{#if placement.shared}
									<Badge variant="secondary">{m.links_shared()}</Badge>
								{:else}
									<span class="font-medium tabular-nums"
										>{report?.partial && placement.clicks === 0
											? '-'
											: formatClicks(placement.clicks)}</span
									>
								{/if}
								<ThemeIcon role="chevron-right" class="size-4 shrink-0 text-muted-foreground" />
							</a>
						</li>
					{/each}
				</ul>
			</Panel>
			{#if placements.some((placement) => placement.shared)}
				<p class="text-xs text-muted-foreground">{m.links_shared_reason()}</p>
			{/if}
			{#if attributable && networkClicks}
				<p class="text-xs text-muted-foreground">{m.links_click_counts()}</p>
			{/if}
		{/if}
	</div>
{:else if report && hasLinks}
	<section class="flex flex-wrap items-center justify-between gap-3 border-y py-4">
		<p class="text-sm">{m.links_untracked()}</p>
		{#if onreuse}
			<Button variant="outline" disabled={reusing} onclick={onreuse}
				>{m.links_use_in_new_post()}</Button
			>
		{/if}
	</section>
{/if}
