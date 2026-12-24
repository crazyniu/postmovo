<script lang="ts">
	// PostMovo fork: a post's details in a side drawer, as Zernio's: what was
	// written, how it stands on each channel, each channel's own settings, and
	// the numbers once it is out. It opens over the Posts page from any view,
	// so the list stays where it was. Numbers are the stored ones Insights
	// already holds; opening the drawer asks no network for anything.
	import type { Snippet } from 'svelte';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		analyticsOverviewQueryOptions,
		capabilityCatalogQueryOptions
	} from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import MediaPreviewImage from '#lib/components/media-preview-image.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { publicationStatusLabel } from '#lib/publication-status.ts';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { settingLabel } from '#lib/setting-label.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { catalogWords, loadCatalogWords } from '../composer/catalog-words.svelte.ts';
	import { choiceLabel, plainWords, settingText } from '../composer/option-labels.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { serverWords } from '../server-words.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { addDays } from './calendar.ts';
	import { renditionChannel } from './channel-name.ts';
	import { offNetwork } from './network-deletion.ts';
	import { videoFormat } from './post-details.ts';
	import { renditionTitle, sharedTitle } from './post-title.ts';
	import PostWords from './post-words.svelte';
	import PostIdChip from './post-id-chip.svelte';
	import { numberLabels, shortNumber } from './number-labels.ts';
	import {
		numbersByRendition,
		reportedKeys,
		type NumberKey,
		type PostNumbers
	} from './post-numbers.ts';
	import { handedOver, postedByPerson, postTone, sumNumbers, type PostRow } from './post-views.ts';
	import {
		dayInZone,
		postText,
		postVideo,
		renditionSentTime,
		renditionTime,
		type Publication,
		type Rendition
	} from './queue.ts';

	let {
		open = $bindable(false),
		row,
		workspaceId,
		timeZone,
		accountByID,
		formatDateTime,
		tags = [],
		numbers,
		previous,
		next,
		destination,
		footer
	}: {
		open?: boolean;
		row: PostRow<Publication> | null;
		workspaceId: string;
		timeZone: string;
		accountByID: ReadonlyMap<string, SocialAccount>;
		formatDateTime: (at: string | undefined) => string;
		tags?: readonly Tag[];
		/** Numbers the page already read, by rendition: shown until the post's own arrive. */
		numbers?: ReadonlyMap<string, PostNumbers>;
		/** Open the listed post before or after this one. */
		previous?: () => void;
		next?: () => void;
		/** What can be done about one destination: retry, reconnect, its network state. */
		destination?: Snippet<[Publication, Rendition]>;
		/** The post's actions, pinned under the details. */
		footer?: Snippet<[Publication]>;
	} = $props();

	const publication = $derived(row?.publication ?? null);
	const renditions = $derived(publication?.renditions ?? []);
	const channelOf = (rendition: Rendition) =>
		renditionChannel(rendition, accountByID.get(rendition.social_account_id));
	const blocks = $derived.by(() => {
		if (!publication) return [];
		const segments = (publication.segments ?? []).filter(
			(segment) => segment.title?.trim() || segment.body.trim()
		);
		if (segments.length) {
			return segments.map((segment) => ({
				id: segment.id,
				title: segment.title?.trim() ?? '',
				body: segment.body.trim()
			}));
		}
		const text = postText(publication);
		return text ? [{ id: 'source', title: '', body: text }] : [];
	});
	const media = $derived.by(() => {
		if (!publication) return [];
		const seen = new Set<string>();
		return [
			...(publication.media ?? []),
			...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
		].filter((item) => {
			if (seen.has(item.id)) return false;
			seen.add(item.id);
			return true;
		});
	});
	const hasVideo = $derived(Boolean(publication && postVideo(publication)));

	function when(rendition: Rendition) {
		if (!publication) return '';
		const at =
			rendition.status === 'published' || rendition.status === 'failed'
				? renditionSentTime(publication, rendition)
				: renditionTime(publication, rendition);
		return formatDateTime(at);
	}
	function postURL(rendition: Rendition) {
		if (offNetwork(rendition)) return '';
		return rendition.external_url || rendition.delivery?.external_url || '';
	}
	const capabilities = createQuery(() => ({
		...capabilityCatalogQueryOptions(queryAPI),
		enabled: open
	}));
	void loadCatalogWords();

	// Each destination's own settings, in words. Settings with nothing to
	// show (empty, or nested provider data) are left out.
	function settingRows(rendition: Rendition) {
		const rows: { label: string; value: string }[] = [];
		const title = renditionTitle(rendition);
		if (title) rows.push({ label: m.workflows_sample_title(), value: title });
		const format = videoFormat(rendition, hasVideo);
		if (format) {
			rows.push({
				label: m.video_editor_format(),
				value: format === 'short' ? m.postmovo_format_short() : m.common_video()
			});
		}
		const definitions =
			capabilities.data?.capabilities?.find(
				(item) =>
					item.provider === rendition.platform && item.output_profile === rendition.output_profile
			)?.settings ?? [];
		for (const [key, value] of Object.entries(rendition.settings ?? {})) {
			const setting = definitions.find((item) => item.key === key);
			// A board or category chosen from the network's list is stored as its id.
			if (setting?.options_source && setting.options_source !== 'tiktok_privacy_levels') continue;
			const text = settingText(key).safeParse(value);
			if (!text.success || !text.data || (key.endsWith('title') && text.data === title)) continue;
			const choice = setting?.options?.find((option) => option === value);
			rows.push({
				label: setting ? catalogWords(settingLabel(setting)) : plainWords(key),
				value: choice ? choiceLabel(key, choice) : text.data
			});
		}
		return rows;
	}

	// Numbers come from Insights for the days around the post going out; its
	// channels can go out on different days.
	const sent = $derived(renditions.filter((rendition) => rendition.status === 'published'));
	const sentDays = $derived.by(() => {
		if (!publication) return [];
		const post = publication;
		return sent
			.map((rendition) => dayInZone(renditionSentTime(post, rendition) || new Date(), timeZone))
			.sort();
	});
	const numbersQuery = createInfiniteQuery(() => ({
		...analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			days: 0,
			from: sentDays.length ? addDays(sentDays[0], -1) : '',
			to: sentDays.length ? addDays(sentDays[sentDays.length - 1], 1) : '',
			accountIds: sent.map((rendition) => rendition.social_account_id),
			sort: 'newest',
			limit: 100
		}),
		enabled: Boolean(workspaceId) && open && sentDays.length > 0
	}));
	// Until this post's numbers are read, and when reading fails, the ones the
	// page has stand in. The query itself holds the last post's meanwhile.
	const read = $derived(numbersQuery.isPlaceholderData ? undefined : numbersQuery.data?.pages);
	const byRendition = $derived(
		read ? numbersByRendition(read) : (numbers ?? new Map<string, PostNumbers>())
	);
	const totals = $derived(
		sumNumbers(
			sent.map((rendition) => rendition.id),
			byRendition
		)
	);
	const reported = $derived(reportedKeys(totals));
	// A failure is what someone opens the details for, so it stays above the numbers.
	const numbersFirst = $derived(!renditions.some((rendition) => rendition.status === 'failed'));
	// Community opens on the post's comments, as Insights links them.
	function commentsHref(rendition: Rendition | undefined) {
		if (!publication || !rendition || !byRendition.get(rendition.id)?.comments) return '';
		const query = new URLSearchParams({
			show: 'all',
			post: rendition.id,
			publication: publication.id
		});
		return resolveAppPath(`/community?${query}`);
	}
	const heading = 'mb-2 text-sm font-semibold';
	let sheet = $state<HTMLElement | null>(null);
</script>

{#snippet step(label: string, icon: 'chevron-left' | 'chevron-right', go: (() => void) | undefined)}
	<!-- At either end the button keeps the focus, so the keyboard can turn back. -->
	<Button
		variant="ghost"
		size="icon-sm"
		class={['[@media(pointer:coarse)]:size-11', !go && 'opacity-40']}
		aria-label={label}
		aria-disabled={!go}
		onclick={() => go?.()}><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}

{#snippet value(from: PostNumbers | undefined, key: NumberKey, rendition: Rendition | undefined)}
	{@const href = key === 'comments' ? commentsHref(rendition) : ''}
	{#if href}
		<a
			{href}
			class="rounded-sm underline decoration-muted-foreground/50 underline-offset-4 hover:decoration-current focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			onclick={() => (open = false)}>{shortNumber(from, key)}</a
		>
	{:else}{shortNumber(from, key)}{/if}
{/snippet}

{#snippet analytics()}
	{#if sent.length > 0}
		<section aria-labelledby="post-drawer-analytics" data-testid="post-drawer-analytics">
			<h3 id="post-drawer-analytics" class={heading}>{m.common_analytics()}</h3>
			{#if reported.length > 0}
				<dl class="grid grid-cols-2 overflow-hidden rounded-xl border bg-card sm:grid-cols-4">
					{#each reported as key (key)}
						{@const Icon = numberLabels[key].icon}
						<div class="-me-px -mb-px border-e border-b p-3">
							<dt class="text-xs text-muted-foreground">{numberLabels[key].label()}</dt>
							<dd class="mt-1 flex items-center gap-2 text-lg font-semibold tabular-nums">
								<Icon class="size-4 text-muted-foreground" aria-hidden="true" />
								{@render value(totals, key, sent.length === 1 ? sent[0] : undefined)}
							</dd>
						</div>
					{/each}
				</dl>
				<!-- One channel's numbers are the totals above. -->
				{#if sent.length > 1}
					<div class="mt-3 overflow-x-auto rounded-xl border bg-card">
						<table class="w-full text-sm">
							<thead class="bg-muted/40 text-xs text-muted-foreground">
								<tr>
									<th scope="col" class="py-2 ps-3 pe-2 text-start font-medium"
										>{m.common_channel()}</th
									>
									{#each reported as key (key)}
										<th
											scope="col"
											class="px-2 py-2 text-end font-medium whitespace-nowrap last:pe-3"
											>{numberLabels[key].label()}</th
										>
									{/each}
								</tr>
							</thead>
							<tbody class="divide-y">
								{#each sent as rendition (rendition.id)}
									<tr>
										<th scope="row" class="py-2 ps-3 pe-2 text-start font-normal whitespace-nowrap">
											<span class="flex items-center gap-2">
												<PlatformTile
													platform={rendition.platform}
													glyph={12}
													class="size-5 shrink-0 rounded"
												/>{getPlatformName(rendition.platform)}
											</span>
										</th>
										{#each reported as key (key)}
											<td class="px-2 py-2 text-end tabular-nums last:pe-3"
												>{@render value(byRendition.get(rendition.id), key, rendition)}</td
											>
										{/each}
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			{:else if numbersQuery.isError}
				<InlineNotice tone="error" message={m.analytics_failed_load()}>
					{#snippet actions()}
						<Button variant="outline" size="sm" onclick={() => void numbersQuery.refetch()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{:else if !read}
				<Skeleton class="h-[4.5rem] rounded-xl" />
			{:else}
				<p class="text-muted-foreground">{m.postmovo_post_no_numbers()}</p>
			{/if}
		</section>
	{/if}
{/snippet}

<Sheet.Root bind:open>
	<!-- The details take the focus themselves, so opening them rings no button. -->
	<Sheet.Content
		bind:ref={sheet}
		onOpenAutoFocus={(event) => {
			event.preventDefault();
			sheet?.focus();
		}}
		side="right"
		class="gap-0 text-sm outline-none data-[side=right]:w-full data-[side=right]:sm:max-w-xl"
		data-testid="post-drawer"
	>
		<Sheet.Header
			class="min-h-16 flex-row items-center gap-3 border-b px-4 py-3 pe-16 sm:px-5 sm:pe-16 [@media(pointer:coarse)]:min-h-19"
		>
			<Sheet.Title class="text-base font-semibold">{m.publication_detail_title()}</Sheet.Title>
			{#if previous || next}
				<div class="ms-auto flex items-center gap-1">
					{@render step(m.postmovo_post_previous(), 'chevron-left', previous)}
					{@render step(m.postmovo_post_next(), 'chevron-right', next)}
				</div>
			{/if}
		</Sheet.Header>
		{#if publication && row}
			<!-- The next post starts at its top. -->
			{#key publication.id}
				<div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-4 py-4 sm:px-5">
					<div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground">
						<Badge tone={row.tone}>{row.status}</Badge>
						{#if row.at}<span>{formatDateTime(row.at)}</span>{/if}
						{#each tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
						<span class="ms-auto"><PostIdChip id={publication.id} /></span>
					</div>

					{#if numbersFirst}{@render analytics()}{/if}

					<section aria-labelledby="post-drawer-content" data-testid="post-drawer-content">
						<h3 id="post-drawer-content" class={heading}>{m.settings_instance_content()}</h3>
						<div class="space-y-3 rounded-xl border bg-card p-3">
							{#each blocks as block, index (block.id)}
								{@const title = index === 0 ? sharedTitle(publication) || block.title : block.title}
								<div class={[index > 0 && 'border-t pt-3']}>
									{#if title}<p dir="auto" class="mb-1 font-semibold">{title}</p>{/if}
									{#if block.body}<PostWords {publication} text={block.body} />{/if}
								</div>
							{:else}
								<p class="text-muted-foreground">{m.common_untitled_post()}</p>
							{/each}
							{#if media.length}
								<ul class="flex flex-wrap gap-2">
									{#each media as item (item.id)}
										<li
											class="relative size-20 overflow-hidden rounded-lg border bg-muted"
											title={item.original_filename}
										>
											{#if item.poster_thumbnail_url}
												<img
													src={getAuthenticatedMediaURL(item.poster_thumbnail_url)}
													alt={item.alt_text ?? ''}
													loading="lazy"
													class="size-full object-cover"
													onerror={(event) => {
														// A poster whose file is gone leaves the plain tile, not a broken image.
														event.currentTarget.setAttribute('hidden', '');
													}}
												/>
											{:else if item.mime_type?.startsWith('image/')}
												<MediaPreviewImage
													mediaId={item.id}
													alt={item.alt_text ?? ''}
													class="size-full object-cover"
												/>
											{:else}
												<span class="block size-full bg-foreground/70"></span>
											{/if}
											{#if item.mime_type?.startsWith('video/')}
												<span
													class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
													aria-hidden="true"
													><ProtectedIcon icon="play" class="size-5 fill-current" /></span
												>
											{/if}
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					</section>

					<section aria-labelledby="post-drawer-platforms" data-testid="post-drawer-platforms">
						<h3 id="post-drawer-platforms" class={heading}>{m.postmovo_sidebar_channels()}</h3>
						<ul class="divide-y rounded-xl border bg-card">
							{#each renditions as rendition (rendition.id)}
								{@const channel = channelOf(rendition)}
								{@const url = postURL(rendition)}
								<li class="p-3">
									<div class="flex items-center gap-3">
										<SocialAccountAvatar
											name={channel.name}
											platform={rendition.platform}
											avatarUrl={channel.avatarUrl}
										/>
										<div class="min-w-0 flex-1">
											<p class="flex min-w-0 items-center gap-1.5 font-medium">
												<span class="truncate">{channel.name}</span>
												{#if url}
													<a
														href={url}
														target="_blank"
														rel="noopener noreferrer"
														class="shrink-0 rounded-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
														aria-label={m.publication_view_on_platform({
															platform: getPlatformName(rendition.platform)
														})}
														title={m.publication_view_on_platform({
															platform: getPlatformName(rendition.platform)
														})}><ThemeIcon role="external-link" class="size-4" /></a
													>
												{/if}
											</p>
											<p class="truncate text-xs text-muted-foreground">
												{getPlatformName(
													rendition.platform
												)}{#if when(rendition)}{` · ${when(rendition)}`}{/if}
											</p>
										</div>
										<Badge
											tone={handedOver(rendition)
												? 'warning'
												: postTone(triesAgain(rendition) ? 'retrying' : rendition.status)}
											>{handedOver(rendition)
												? m.postmovo_publish_finish_in({
														platform: getPlatformName(rendition.platform)
													})
												: postedByPerson(rendition)
													? m.postmovo_publish_by_you()
													: publicationStatusLabel(
															triesAgain(rendition) ? 'retrying' : rendition.status
														)}</Badge
										>
									</div>
									{#if handedOver(rendition)}
										<p class="mt-2 text-xs text-muted-foreground">
											{m.postmovo_publish_finish_help({
												platform: getPlatformName(rendition.platform)
											})}
										</p>
									{/if}
									{#if postedByPerson(rendition)}
										<p class="mt-2 text-xs text-muted-foreground">
											{m.postmovo_publish_by_you_help()}
										</p>
									{/if}
									{#if rendition.status === 'failed' && rendition.error_message}
										<p
											class={[
												'mt-2 text-xs',
												triesAgain(rendition) ? 'text-muted-foreground' : 'text-destructive'
											]}
										>
											{serverWords(rendition.error_message)}
										</p>
									{/if}
									{#if destination}{@render destination(publication, rendition)}{/if}
								</li>
							{:else}
								<li class="p-3 text-muted-foreground">{m.postmovo_posts_no_channel()}</li>
							{/each}
						</ul>
					</section>

					{#if renditions.length}
						<section aria-labelledby="post-drawer-settings" data-testid="post-drawer-settings">
							<h3 id="post-drawer-settings" class={heading}>{m.common_settings()}</h3>
							<div class="divide-y rounded-xl border bg-card">
								{#each renditions as rendition (rendition.id)}
									{@const rows = settingRows(rendition)}
									{@const own = postText(publication, rendition)}
									<details class="group">
										<summary
											class="flex min-h-12 cursor-pointer list-none items-center gap-2.5 px-3 select-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset [&::-webkit-details-marker]:hidden"
										>
											<ThemeIcon
												role="chevron-right"
												class="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-90 motion-reduce:transition-none"
											/>
											<PlatformTile
												platform={rendition.platform}
												glyph={14}
												class="size-6 shrink-0 rounded-md"
											/>
											<span class="font-medium">{getPlatformName(rendition.platform)}</span>
											<span class="shrink-0 text-xs text-muted-foreground tabular-nums"
												>{m.postmovo_posts_characters({ count: own.length })}</span
											>
											<span class="ms-auto min-w-0 truncate text-xs text-muted-foreground"
												>{channelOf(rendition).name}</span
											>
										</summary>
										<dl class="space-y-2 border-t bg-muted/20 px-3 py-3 text-xs">
											{#each rows as item, index (index)}
												<div class="grid grid-cols-[9rem_minmax(0,1fr)] gap-2">
													<dt class="text-muted-foreground">{item.label}</dt>
													<dd class="[overflow-wrap:anywhere] whitespace-pre-wrap">{item.value}</dd>
												</div>
											{:else}
												<p class="text-muted-foreground">{m.postmovo_posts_no_settings()}</p>
											{/each}
										</dl>
									</details>
								{/each}
							</div>
						</section>
					{/if}

					{#if !numbersFirst}{@render analytics()}{/if}
				</div>
			{/key}
			{#if footer}
				<div
					class="flex flex-wrap items-center gap-2 border-t bg-background px-4 py-3 sm:px-5"
					data-testid="post-drawer-actions"
				>
					{@render footer(publication)}
				</div>
			{/if}
		{/if}
	</Sheet.Content>
</Sheet.Root>
