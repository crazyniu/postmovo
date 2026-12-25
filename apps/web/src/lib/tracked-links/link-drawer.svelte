<script lang="ts">
	// One short link: where it leads, how often it was opened, the posts that
	// carry it and what it was before.
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { commaList, dotted, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ActionButtons from '#lib/postmovo/kit/action-buttons.svelte';
	import type { MoreAction } from '#lib/postmovo/kit/actions.ts';
	import { linkReportQuery, type TrackedLink } from '#lib/query/tracked-links.ts';
	import ClickReport from './click-report.svelte';
	import { formatDate, formatMoment, shortLabel } from './format.ts';
	import LinkStatus from './link-status.svelte';

	let {
		open = $bindable(false),
		workspaceId,
		linkId,
		actionsFor
	}: {
		open?: boolean;
		workspaceId: string;
		linkId: string;
		actionsFor: (link: TrackedLink) => readonly MoreAction[];
	} = $props();

	let days = $state(30);
	const query = createQuery(() => ({
		...linkReportQuery(workspaceId, { link_id: linkId, days }),
		enabled: open && Boolean(workspaceId),
		placeholderData: keepPreviousData
	}));
	const report = $derived(query.data);
	// While another link loads, the numbers of the one before are still here.
	const link = $derived(report?.links.find((item) => item.id === linkId));
	// One post can place the same link on several accounts; list the post once.
	const posts = $derived.by(() => {
		const byPost = new Map<
			string,
			{ id: string; title: string; publishedAt: string; platforms: string[] }
		>();
		for (const placement of report?.placements ?? []) {
			const post = byPost.get(placement.publication_id) ?? {
				id: placement.publication_id,
				title: placement.title,
				publishedAt: placement.published_at,
				platforms: []
			};
			if (!post.platforms.includes(placement.platform)) post.platforms.push(placement.platform);
			byPost.set(placement.publication_id, post);
		}
		return [...byPost.values()];
	});
	const percent = $derived(
		new Intl.NumberFormat(getLocaleTag(), { style: 'percent', maximumFractionDigits: 1 })
	);
	function trafficShare(weight: number, targets: { weight: number }[]) {
		return percent.format(weight / targets.reduce((sum, target) => sum + target.weight, 0));
	}
</script>

{#snippet badge()}{#if link}<LinkStatus {link} />{/if}{/snippet}
{#snippet buttons()}{#if link}<ActionButtons actions={actionsFor(link)} />{/if}{/snippet}

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="link-drawer">
		<Drawer.Header
			title={link ? link.title || shortLabel(link) : m.links_report_title()}
			description={link?.title ? shortLabel(link) : ''}
			badge={link ? badge : undefined}
			actions={link ? buttons : undefined}
		/>
		<Drawer.Body>
			{#if link && report}
				<Panel title={m.common_details()}>
					<PanelRow icon="external-link" label={m.links_destination()}>
						<a
							class="break-all underline-offset-4 hover:underline"
							href={link.destination}
							target="_blank"
							rel="noopener noreferrer"><bdi>{link.destination}</bdi></a
						>
					</PanelRow>
					{#each link.targets ?? [] as target, index (target.url)}
						<PanelRow icon="sort" label={m.links_split_url({ number: index + 1 })}
							><bdi class="break-all">{target.url}</bdi> · {trafficShare(
								target.weight,
								link.targets ?? []
							)}</PanelRow
						>
					{/each}
					{#if link.next_destination && link.switch_at}
						<PanelRow icon="arrow-right" label={m.links_next_destination()}
							><bdi class="break-all">{link.next_destination}</bdi> · {formatMoment(
								link.switch_at
							)}</PanelRow
						>
					{/if}
					{#if link.campaign}
						<PanelRow icon="launch" label={m.workflows_utm_campaign()}
							><bdi>{link.campaign}</bdi></PanelRow
						>
					{/if}
					{#if link.tags.length}
						<PanelRow icon="tag" label={m.common_tags()}><bdi>{commaList(link.tags)}</bdi></PanelRow
						>
					{/if}
					{#if link.expires_at}
						<PanelRow icon="time" label={m.settings_expires()}
							>{formatMoment(link.expires_at)}</PanelRow
						>
					{/if}
					<PanelRow icon="calendar" label={m.media_created()}
						>{formatDate(link.created_at)}</PanelRow
					>
				</Panel>
				<ClickReport
					{report}
					{days}
					ondays={(value) => (days = value)}
					error={query.isError ? query.error : undefined}
					onretry={() => void query.refetch()}
					filename={link.slug || 'link'}
				/>
				{#if posts.length}
					<Panel title={m.links_used_in()}>
						<ul data-slot="choice-list" data-plain>
							{#each posts as post (post.id)}
								<li>
									<a
										data-slot="choice"
										href={resolveAppPath(`/publications/${encodeURIComponent(post.id)}`)}
									>
										<span class="min-w-0 flex-1">
											<span class="block truncate font-medium"
												><bdi>{post.title || m.common_untitled_post()}</bdi></span
											>
											<span class="block text-muted-foreground"
												>{formatMoment(post.publishedAt)}</span
											>
										</span>
										{#each post.platforms as platform (platform)}
											<PlatformIcon {platform} class="size-4" />
										{/each}
										<ThemeIcon role="chevron-right" class="size-4 text-muted-foreground" />
									</a>
								</li>
							{/each}
						</ul>
					</Panel>
				{/if}
				{#if report.versions && report.versions.length > 1}
					<Panel title={m.common_version_history()}>
						<ol data-slot="choice-list" data-plain>
							{#each report.versions as version (version.revision)}
								<li>
									<div data-slot="choice">
										<div class="grid min-w-0 gap-1">
											<p class="text-muted-foreground">
												{dotted([
													`v${version.revision}`,
													formatMoment(version.changed_at),
													version.status === 'paused' && m.workflows_paused(),
													version.status === 'archived' && m.engagement_archived()
												])}
											</p>
											{#if version.targets?.length}
												{#each version.targets as target (target.url)}
													<p class="break-all">
														<bdi>{target.url}</bdi> · {trafficShare(target.weight, version.targets)}
													</p>
												{/each}
											{:else}
												<p class="break-all"><bdi>{version.destination}</bdi></p>
											{/if}
											{#if version.next_destination && version.switch_at}
												<p class="break-all">
													{formatMoment(version.switch_at)} · <bdi>{version.next_destination}</bdi>
												</p>
											{/if}
										</div>
									</div>
								</li>
							{/each}
						</ol>
					</Panel>
				{/if}
			{:else if query.isError && errorStatus(query.error) !== 404}
				<InlineNotice tone="error" message={toUserMessage(query.error, m.links_report_failed())}>
					{#snippet actions()}
						<Button variant="outline" onclick={() => void query.refetch()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{:else if query.isPending || query.isPlaceholderData}
				<Skeleton class="h-32 w-full" />
				<Skeleton class="h-56 w-full" />
			{:else}
				<EmptyState themeIconRole="link" title={m.links_not_found()} variant="muted" />
			{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
