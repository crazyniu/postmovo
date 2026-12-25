<script lang="ts">
	// PostMovo fork: the result of a post that goes out now, in place of the editor:
	// what happened, one row per channel, and the two ways on.
	import { createQuery } from '@tanstack/svelte-query';
	import { Spinner } from '@openpost/ui/components/spinner';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import type { components } from '#lib/api/types.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { reconnectAction } from '#lib/postmovo/channels/reconnect.ts';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { deliveryOutcomeSummary, deliveryStanding } from '#lib/delivery-outcome.ts';
	import DestinationNoticeList from './destination-notice-list.svelte';
	import type { DestinationNotice } from './compose/setting-rules';
	import PublicationDeliveryCard from './publication-delivery-card.svelte';

	type Rendition = components['schemas']['RenditionActionOutcome'];

	let {
		workspaceId,
		renditions,
		notices = [],
		accountLabels = {},
		accountAvatars = {},
		workspaceActivated = false,
		retryingRenditionID = '',
		onRetry,
		onEdit,
		onManualResolution,
		onCreateAnother,
		onDone
	}: {
		workspaceId: string;
		renditions: Rendition[];
		/** Provider notices for the destinations that were just published. */
		notices?: DestinationNotice[];
		accountLabels?: Record<string, string>;
		accountAvatars?: Record<string, string | null | undefined>;
		workspaceActivated?: boolean;
		retryingRenditionID?: string;
		onRetry: (renditionID: string) => void | Promise<void>;
		/** Opens the post again for the channels that did not get it. */
		onEdit: (renditionID: string) => void | Promise<void>;
		onManualResolution: (renditionID: string) => void | Promise<void>;
		onCreateAnother: () => void | Promise<void>;
		onDone: () => void | Promise<void>;
	} = $props();

	// Publishing may be what finds out that a channel is signed out.
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accountOf = (rendition: Rendition) =>
		accountsQuery.data?.find(({ id }) => id === rendition.social_account_id);
	const summary = $derived(deliveryOutcomeSummary(renditions));
	const problems = $derived(summary.failed + summary.manual);
	const heading = $derived(
		problems
			? m.postmovo_result_problems({ count: problems, total: renditions.length })
			: summary.pending
				? m.theme_editor_publishing()
				: summary.handed
					? m.publication_delivery_awaiting_user()
					: m.activity_status_published()
	);
</script>

<section
	class="mx-auto w-full max-w-2xl px-4 py-10 md:py-16"
	aria-labelledby="composer-delivery-outcomes-heading"
	data-testid="composer-delivery-feedback"
>
	<div class="flex flex-col items-center text-center" role="status" aria-live="polite">
		{#if problems}
			<ProtectedIcon icon="warning" class="size-9 text-destructive" />
		{:else if summary.pending}
			<Spinner class="size-9 text-muted-foreground" />
		{:else}
			<ProtectedIcon icon="success" class="size-9 text-success-foreground" />
		{/if}
		<h2 id="composer-delivery-outcomes-heading" class="mt-4 text-lg font-semibold">{heading}</h2>
		{#if workspaceActivated && !problems}
			<p class="mt-1 text-sm text-muted-foreground">{m.workspace_activation_description()}</p>
		{/if}
	</div>

	<div class="mt-6 divide-y rounded-xl border bg-card px-4">
		{#each renditions as rendition (rendition.id)}
			<!-- Until the worker picks it up, a post shared now still counts as scheduled. -->
			<PublicationDeliveryCard
				rendition={deliveryStanding(rendition) === 'scheduled'
					? { ...rendition, status: 'publishing' }
					: rendition}
				variant="compact"
				destinationLabel={accountLabels[rendition.social_account_id]}
				accountAvatarUrl={accountAvatars[rendition.social_account_id] ?? ''}
				retrying={retryingRenditionID === rendition.id}
				{onRetry}
				{onEdit}
				onReconnect={reconnectAction(accountOf(rendition))}
				{onManualResolution}
			/>
		{/each}
	</div>
	<DestinationNoticeList {notices} {accountLabels} class="mt-3" />

	<div class="mt-6 flex flex-col-reverse justify-center gap-2 sm:flex-row">
		<Button variant="outline" onclick={onCreateAnother}>
			{m.workspace_activation_create_another()}
		</Button>
		<!-- A refused post is the next thing to do, not leaving. -->
		<Button variant={problems ? 'outline' : 'default'} onclick={onDone}>{m.common_done()}</Button>
	</div>
</section>
