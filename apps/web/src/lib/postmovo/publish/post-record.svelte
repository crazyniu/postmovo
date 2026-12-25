<script lang="ts">
	// PostMovo fork: the record of a post that is out, going out or failed. One
	// readable column (what was posted, its numbers, how it went on each channel,
	// its links) beside a compact preview, with the activity log closed until
	// asked for.
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { components } from '#lib/api/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { publicationStatusLabel, publicationStatusTone } from '#lib/publication-status.ts';
	import { commentsHref } from '../community/comments-href.ts';
	import { renditionChannel } from './channel-name.ts';
	import ChannelNumbers from './channel-numbers.svelte';
	import { missingNumbers } from './missing-numbers.ts';
	import NumbersSection from './numbers-section.svelte';
	import { createPostAnalytics } from './post-analytics.svelte.ts';
	import { sharedTitle } from './post-title.ts';
	import PostWords from './post-words.svelte';

	type Publication = components['schemas']['PublicationResponse'];
	type Rendition = NonNullable<Publication['renditions']>[number];

	let {
		publication,
		when,
		blocks,
		showNumbers = false,
		canRefresh = false,
		notices,
		results,
		channel,
		preview,
		history
	}: {
		publication: Publication;
		when: string;
		blocks: { id: string; title: string; body: string }[];
		/** Clients who only approve posts cannot read numbers. */
		showNumbers?: boolean;
		canRefresh?: boolean;
		notices: Snippet;
		results?: Snippet;
		channel: Snippet<[Rendition]>;
		preview?: Snippet;
		history: Snippet;
	} = $props();

	// The log is long and rarely needed: it loads when first opened.
	let historyOpen = $state(false);
	const renditions = $derived(publication.renditions ?? []);
	const failures = $derived(renditions.filter((rendition) => rendition.status === 'failed'));
	const status = $derived(
		failures.length > 0 && failures.every(triesAgain) ? 'retrying' : publication.status
	);
	const title = $derived(sharedTitle(publication));
	const sent = $derived(
		showNumbers ? renditions.filter((rendition) => rendition.status === 'published') : []
	);
	const analytics = createPostAnalytics(() => ({
		workspaceId: publication.workspace_id,
		publicationId: publication.id,
		renditionIds: sent.map((rendition) => rendition.id),
		sentAt: publication.actual_run_at ?? '',
		enabled: showNumbers
	}));
	const missingOn = (rendition: Rendition) =>
		missingNumbers(
			rendition,
			renditionChannel(rendition, undefined).name,
			analytics.reportByRendition.get(rendition.id)
		);
	const commentsOf = (rendition: Rendition) =>
		commentsHref({ publicationId: publication.id, renditionId: rendition.id });
	// The numbers of a post on one channel are its totals.
	const only = $derived(sent.length === 1 ? sent[0] : undefined);
	const failed = $derived(renditions.some((rendition) => rendition.status === 'failed'));
</script>

{#snippet numbers()}
	{#if sent.length > 0}
		<NumbersSection
			{analytics}
			missing={only && missingOn(only)}
			accountId={only?.social_account_id}
			commentsHref={only && commentsOf(only)}
			{canRefresh}
			headingLevel={2}
		/>
	{/if}
{/snippet}

<div
	class={[
		'mx-auto grid w-full max-w-6xl gap-6',
		preview && 'lg:grid-cols-[minmax(0,1fr)_minmax(0,24rem)] lg:items-start'
	]}
	data-testid="post-record"
>
	<div class="min-w-0 space-y-6">
		{@render notices()}

		<section class="rounded-xl border bg-card p-4 sm:p-5" data-testid="post-record-summary">
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
				<Badge variant={publicationStatusTone(status)}>{publicationStatusLabel(status)}</Badge>
				<span>{when}</span>
			</div>
			<div class="mt-3 space-y-4">
				{#each blocks as block, index (block.id)}
					<div class={[index > 0 && 'border-t pt-4']}>
						{#if index === 0 && title}
							<h2 dir="auto" class="mb-1 font-semibold">{title}</h2>
						{:else if block.title && block.title !== publication.title}
							<h2 dir="auto" class="mb-1 font-semibold">{block.title}</h2>
						{/if}
						{#if block.body}<PostWords {publication} text={block.body} />{/if}
					</div>
				{/each}
			</div>
		</section>

		{#if !failed}{@render numbers()}{/if}

		<section aria-labelledby="post-record-channels">
			<h2 id="post-record-channels" class="mb-2 text-sm font-semibold">
				{m.postmovo_sidebar_channels()}
			</h2>
			<div class="divide-y rounded-xl border bg-card px-4" data-testid="post-record-channels">
				{#each renditions as rendition (rendition.id)}
					<div>
						{@render channel(rendition)}
						{#if !only && sent.includes(rendition)}
							<div class="-mt-2 pb-3">
								<ChannelNumbers
									numbers={analytics.byRendition.get(rendition.id)}
									missing={missingOn(rendition)}
									accountId={rendition.social_account_id}
									commentsHref={commentsOf(rendition)}
								/>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</section>

		{#if failed}{@render numbers()}{/if}

		{@render results?.()}

		<Collapsible.Root
			bind:open={historyOpen}
			class="group rounded-xl bg-card ring-1 ring-foreground/10"
			data-testid="post-record-activity"
		>
			<Collapsible.Trigger
				class="flex w-full items-center gap-2 rounded-xl px-4 py-3 text-start text-sm font-medium outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
			>
				<ThemeIcon role="history" class="size-4 text-muted-foreground" />
				<span class="flex-1">{m.postmovo_post_record_activity()}</span>
				<ThemeIcon
					role="chevron-down"
					class="size-4 text-muted-foreground transition-transform group-data-[state=open]:rotate-180 motion-reduce:transition-none"
				/>
			</Collapsible.Trigger>
			<Collapsible.Content class="border-t px-4 py-4">{@render history()}</Collapsible.Content>
		</Collapsible.Root>
	</div>

	{#if preview}
		<aside class="min-w-0" aria-labelledby="post-record-preview">
			<h2 id="post-record-preview" class="mb-2 text-sm font-semibold">{m.compose_preview()}</h2>
			{@render preview()}
		</aside>
	{/if}
</div>
