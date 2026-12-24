<script lang="ts">
	// PostMovo fork: a post's details in a side drawer: what was written, the
	// numbers once it is out, how it stands on each channel, and each channel's
	// own settings. It opens over the Posts page from any view and over
	// Insights, so the list stays where it was. Opening it asks no network for
	// anything; its refresh button does.
	import type { Snippet } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { capabilityCatalogQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { publicationStatusLabel } from '#lib/publication-status.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { settingLabel } from '#lib/setting-label.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { commentsHref } from '../community/comments-href.ts';
	import { catalogWords, loadCatalogWords } from '../composer/catalog-words.svelte.ts';
	import { choiceLabel, plainWords, settingText } from '../composer/option-labels.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { serverWords } from '../server-words.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { renditionChannel } from './channel-name.ts';
	import ChannelNumbers from './channel-numbers.svelte';
	import { missingNumbers } from './missing-numbers.ts';
	import { offNetwork } from './network-deletion.ts';
	import NumbersSection from './numbers-section.svelte';
	import { createPostAnalytics } from './post-analytics.svelte.ts';
	import { videoFormat } from './post-details.ts';
	import PostIdChip from './post-id-chip.svelte';
	import type { PostNumbers } from './post-numbers.ts';
	import PostSummary from './post-summary.svelte';
	import { renditionTitle } from './post-title.ts';
	import {
		awaitsVideoApproval,
		handedOver,
		postedByPerson,
		postTone,
		type PostRow
	} from './post-views.ts';
	import {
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
		accountByID,
		formatDateTime,
		tags = [],
		numbers,
		canRefresh = false,
		previous,
		next,
		destination,
		footer
	}: {
		open?: boolean;
		/** Null while the post is still being read. */
		row: PostRow<Publication> | null;
		workspaceId: string;
		accountByID: ReadonlyMap<string, SocialAccount>;
		formatDateTime: (at: string | undefined) => string;
		tags?: readonly Tag[];
		/** Numbers the page already read, by rendition: shown until the post's own arrive. */
		numbers?: ReadonlyMap<string, PostNumbers>;
		/** Whether this person may ask the networks for newer numbers. */
		canRefresh?: boolean;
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

	const sent = $derived(renditions.filter((rendition) => rendition.status === 'published'));
	const analytics = createPostAnalytics(() => ({
		workspaceId,
		publicationId: publication?.id ?? '',
		renditionIds: sent.map((rendition) => rendition.id),
		sentAt: row?.at ?? '',
		held: numbers,
		enabled: open
	}));
	const missingOn = (rendition: Rendition) =>
		missingNumbers(
			rendition,
			channelOf(rendition).name,
			analytics.reportByRendition.get(rendition.id)
		);
	// The numbers of a post on one channel are its totals.
	const only = $derived(sent.length === 1 ? sent[0] : undefined);
	// A failure is what someone opens the details for, so its channel comes first.
	const failed = $derived(renditions.some((rendition) => rendition.status === 'failed'));
	const commentsOf = (rendition: Rendition) =>
		commentsHref({ publicationId: publication?.id ?? '', renditionId: rendition.id });
	const leave = () => (open = false);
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

{#snippet numbersOf()}
	{#if sent.length > 0}
		<NumbersSection
			{analytics}
			missing={only && missingOn(only)}
			accountId={only?.social_account_id}
			commentsHref={only && commentsOf(only)}
			onleave={leave}
			{canRefresh}
		/>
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

					<section aria-label={m.settings_instance_content()} data-testid="post-drawer-content">
						<PostSummary {publication} />
					</section>

					{#if !failed}{@render numbersOf()}{/if}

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
											tone={handedOver(rendition) || awaitsVideoApproval(rendition)
												? 'warning'
												: postTone(triesAgain(rendition) ? 'retrying' : rendition.status)}
											>{handedOver(rendition)
												? m.postmovo_publish_finish_in({
														platform: getPlatformName(rendition.platform)
													})
												: postedByPerson(rendition)
													? m.postmovo_publish_by_you()
													: awaitsVideoApproval(rendition)
														? m.review_pending()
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
									{#if !only && rendition.status === 'published'}
										<ChannelNumbers
											numbers={analytics.byRendition.get(rendition.id)}
											missing={missingOn(rendition)}
											accountId={rendition.social_account_id}
											commentsHref={commentsOf(rendition)}
											onleave={leave}
										/>
									{/if}
									{#if destination}{@render destination(publication, rendition)}{/if}
								</li>
							{:else}
								<li class="p-3 text-muted-foreground">{m.postmovo_posts_no_channel()}</li>
							{/each}
						</ul>
					</section>

					{#if failed}{@render numbersOf()}{/if}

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
		{:else}
			<div class="space-y-6 px-4 py-4 sm:px-5" role="status" aria-label={m.common_loading()}>
				<Skeleton class="h-5 w-40" />
				<Skeleton class="h-36 rounded-xl" />
				<Skeleton class="h-56 rounded-xl" />
			</div>
		{/if}
	</Sheet.Content>
</Sheet.Root>
