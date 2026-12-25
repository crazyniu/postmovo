<script lang="ts">
	// A post's details beside the list: what was written, how it stands on each
	// network, and its numbers once it is out. The Posts page and Analytics open
	// it. Opening asks no network for anything; the refresh button does.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { createRequestedChanges } from '../approvals/requested-changes.svelte.ts';
	import { commentsHref } from '../community/comments-href.ts';
	import ApprovalBanner from '../composer/approval-banner.svelte';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import ChannelNumbers from './channel-numbers.svelte';
	import { renditionChannel } from './channel-name.ts';
	import { missingNumbers } from './missing-numbers.ts';
	import NumbersSection from './numbers-section.svelte';
	import { createPostAnalytics } from './post-analytics.svelte.ts';
	import PostDestination from './post-destination.svelte';
	import PostIdChip from './post-id-chip.svelte';
	import type { PostNumbers } from './post-numbers.ts';
	import PostSummary from './post-summary.svelte';
	import type { PostRow } from './post-views.ts';
	import type { Publication, Rendition } from './queue.ts';

	let {
		open = $bindable(false),
		row,
		workspaceId,
		accountByID,
		formatDateTime,
		tags = [],
		numbers,
		canRefresh = false,
		missing = '',
		onretry,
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
		/** Why there is no post to show: it is gone, or it could not be read. */
		missing?: '' | 'gone' | 'failed';
		onretry?: () => void;
		/** Open the listed post before or after this one. */
		previous?: () => void;
		next?: () => void;
		/** What can be done about one network: try again, sign in again, its deletion there. */
		destination?: Snippet<[Publication, Rendition]>;
		/** The post's actions, at the foot. */
		footer?: Snippet<[Publication]>;
	} = $props();

	const titleId = $props.id();
	const publication = $derived(row?.publication ?? null);
	const renditions = $derived(publication?.renditions ?? []);
	const accountOf = (rendition: Rendition) => accountByID.get(rendition.social_account_id);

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
			renditionChannel(rendition, accountOf(rendition)).name,
			analytics.reportByRendition.get(rendition.id)
		);
	// The numbers of a post on one network are its totals.
	const only = $derived(sent.length === 1 ? sent[0] : undefined);
	const commentsOf = (rendition: Rendition) =>
		commentsHref({ publicationId: publication?.id ?? '', renditionId: rendition.id });
	const leave = () => (open = false);
	const changes = createRequestedChanges(() => ({
		workspaceId,
		publicationId: publication?.id ?? '',
		reviewState: publication?.review_state
	}));
	// Each network says how it stands; a draft has no such word of its own.
	const stateShown = $derived(
		Boolean(publication && (publication.status === 'draft' || !renditions.length))
	);
	let content = $state<HTMLElement | null>(null);
</script>

{#snippet state()}{#if row}<Badge variant={row.tone}>{row.status}</Badge>{/if}{/snippet}
{#snippet step(label: string, icon: 'chevron-left' | 'chevron-right', go: (() => void) | undefined)}
	<!-- At either end the button keeps the focus, so the keyboard can turn back. -->
	<Button
		variant="ghost"
		size="icon-sm"
		class={go ? undefined : 'opacity-40'}
		aria-label={label}
		title={label}
		aria-disabled={!go}
		onclick={() => go?.()}><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}
{#snippet tools()}
	{#if previous || next}
		{@render step(m.postmovo_post_previous(), 'chevron-left', previous)}
		{@render step(m.postmovo_post_next(), 'chevron-right', next)}
	{/if}
	{#if publication}<PostIdChip id={publication.id} />{/if}
{/snippet}

<Drawer.Root bind:open>
	<!-- The details take the focus themselves, so opening them rings no button. -->
	<Drawer.Content
		bind:ref={content}
		size="wide"
		onOpenAutoFocus={(event) => {
			event.preventDefault();
			content?.focus();
		}}
		class="outline-none"
		data-testid="post-drawer"
	>
		<Drawer.Header
			title={m.publication_detail_title()}
			badge={stateShown ? state : undefined}
			{tools}
		/>
		{#if publication && row}
			<!-- The next post starts at its top. -->
			{#key publication.id}
				<Drawer.Body>
					{#if changes.latest}
						<ApprovalBanner state="changes_requested" changes={changes.latest} />
					{/if}
					<section aria-label={m.settings_instance_content()} data-testid="post-drawer-content">
						<PostSummary {publication} />
						{#if tags.length}
							<div class="mt-2 flex flex-wrap gap-1.5">
								{#each tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
							</div>
						{/if}
					</section>

					<section
						class="grid gap-2"
						aria-labelledby="{titleId}-networks"
						data-testid="post-drawer-platforms"
					>
						<h3 id="{titleId}-networks">{m.calendar_platform_filter()}</h3>
						<ul data-slot="choice-list">
							{#each renditions as rendition (rendition.id)}
								<li>
									<PostDestination
										{publication}
										{rendition}
										account={accountOf(rendition)}
										{formatDateTime}
									>
										{#snippet actions()}{@render destination?.(publication, rendition)}{/snippet}
										{#snippet numbers()}
											{#if !only && rendition.status === 'published'}
												<ChannelNumbers
													numbers={analytics.byRendition.get(rendition.id)}
													missing={missingOn(rendition)}
													accountId={rendition.social_account_id}
													commentsHref={commentsOf(rendition)}
													onleave={leave}
												/>
											{/if}
										{/snippet}
									</PostDestination>
								</li>
							{:else}
								<li>
									<div data-slot="choice" data-disabled>{m.postmovo_posts_no_channel()}</div>
								</li>
							{/each}
						</ul>
					</section>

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
				</Drawer.Body>
			{/key}
			{#if footer}
				<Drawer.Footer data-testid="post-drawer-actions"
					>{@render footer(publication)}</Drawer.Footer
				>
			{/if}
		{:else if missing}
			<Drawer.Body>
				{#if missing === 'gone'}
					<EmptyState variant="muted" themeIconRole="search" title={m.postmovo_post_gone()} />
				{:else}
					<InlineNotice tone="error" message={m.load_failed_publication()}>
						{#snippet actions()}
							<Button variant="outline" onclick={onretry}>{m.common_retry()}</Button>
						{/snippet}
					</InlineNotice>
				{/if}
			</Drawer.Body>
		{:else}
			<Drawer.Body role="status" aria-label={m.common_loading()}>
				<Skeleton class="h-56" />
				<Skeleton class="h-28" />
			</Drawer.Body>
		{/if}
	</Drawer.Content>
</Drawer.Root>
