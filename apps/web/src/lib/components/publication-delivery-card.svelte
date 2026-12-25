<script lang="ts">
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { components } from '#lib/api/types.js';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { m } from '#lib/paraglide/messages.js';
	import { serverWords } from '#lib/postmovo/server-words.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { deliveryStanding, triesAgain } from '#lib/delivery-outcome.ts';
	import {
		deliveryNeedsEdit,
		deliveryRecoveryAction,
		deliveryStateLabel
	} from '#lib/delivery-presentation.ts';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	type ApiRendition = components['schemas']['RenditionResponse'];
	type Rendition = Pick<
		ApiRendition,
		'id' | 'platform' | 'status' | 'external_url' | 'delivery' | 'account'
	> &
		Partial<Pick<ApiRendition, 'error_message' | 'error_action' | 'error_retryable'>>;

	let {
		rendition,
		destinationLabel,
		accountAvatarUrl = '',
		variant = 'card',
		retrying = false,
		errorMessage = '',
		onRetry,
		onEdit,
		onReconnect,
		onManualResolution
	}: {
		rendition: Rendition;
		destinationLabel?: string;
		accountAvatarUrl?: string | null;
		variant?: 'card' | 'compact';
		retrying?: boolean;
		/** Overrides the human failure reason when the caller has a better one. */
		errorMessage?: string;
		onRetry?: (renditionID: string) => void | Promise<void>;
		/** Opens the post for editing. Offered instead of Retry when retrying cannot succeed or may post twice. */
		onEdit?: (renditionID: string) => void | Promise<void>;
		/** Signs the channel in again. Pass it only while the channel is signed out. */
		onReconnect?: () => void;
		onManualResolution?: (renditionID: string) => void | Promise<void>;
	} = $props();

	const delivery = $derived(rendition.delivery);
	const externalURL = $derived(delivery?.external_url || rendition.external_url);
	// PostMovo fork: a failed channel that is published again by itself asks nothing of the person.
	const retriesItself = $derived(triesAgain(rendition));
	const presentedState = $derived(retriesItself ? 'retrying' : deliveryStanding(rendition));
	const recoveryAction = $derived(
		retriesItself ? 'none' : deliveryRecoveryAction(delivery, rendition.status)
	);
	const needsEdit = $derived(deliveryNeedsEdit(rendition));
	// Prefer the canonical server-projected destination identity; the explicit
	// avatar prop remains only as a fallback for callers whose rendition type
	// carries no projection (action outcomes) or cached pages read before it.
	const projectedPlatform = $derived(rendition.account?.platform || rendition.platform);
	const platformName = $derived(getPlatformName(projectedPlatform));
	const projectedName = $derived(
		destinationLabel || rendition.account?.display_name || platformName
	);
	const projectedAvatarUrl = $derived(rendition.account?.avatar_url || accountAvatarUrl || '');
	const failed = $derived(['failed', 'rejected', 'manual_resolution'].includes(presentedState));
	// The human reason leads; engine codes stay in the diagnostic report.
	const reason = $derived(
		failed || retriesItself
			? serverWords(errorMessage || rendition.error_message || delivery?.terminal_reason || '') ||
					m.activity_unknown_failure()
			: // It is out, but its network left out the cover, the captions or the playlist.
				serverWords(rendition.status === 'published' ? (rendition.error_message ?? '') : '')
	);
	const tone = $derived.by(() => {
		if (['live', 'published', 'success'].includes(presentedState)) return 'success' as const;
		if (failed) return 'destructive' as const;
		if (
			['queued', 'submitted', 'processing', 'awaiting_user', 'retrying'].includes(presentedState)
		) {
			return 'info' as const;
		}
		return 'secondary' as const;
	});
</script>

<article
	class={[
		'flex min-w-0 items-start gap-3',
		variant === 'card' ? 'rounded-xl border bg-card p-4' : 'py-3'
	]}
>
	<SocialAccountAvatar
		name={projectedName}
		platform={projectedPlatform}
		avatarUrl={projectedAvatarUrl}
		size="sm"
		class="mt-0.5 shrink-0"
	/>
	<div class="min-w-0 flex-1">
		<div class="flex flex-wrap items-center gap-x-2 gap-y-1">
			<p class="min-w-0 truncate font-medium">{projectedName}</p>
			<span class="text-xs text-muted-foreground">{platformName}</span>
			<Badge variant={tone} class="shrink-0">{deliveryStateLabel(presentedState)}</Badge>
		</div>
		{#if reason}
			<p class={['mt-1.5 text-sm', failed ? 'text-destructive' : 'text-muted-foreground']}>
				{reason}
			</p>
		{/if}
		{#if recoveryAction === 'retry' && needsEdit && onEdit}
			<Button class="mt-3" onclick={() => onEdit?.(rendition.id)}>
				{m.publication_delivery_edit_retry()}
			</Button>
		{:else if recoveryAction === 'retry' && onRetry}
			<div class="mt-3 flex flex-wrap gap-2">
				{#if onReconnect}
					<Button onclick={onReconnect}>{m.postmovo_publish_reconnect_channel()}</Button>
				{/if}
				<Button
					variant={onReconnect ? 'outline' : 'default'}
					disabled={retrying}
					onclick={() => onRetry?.(rendition.id)}
				>
					{retrying ? m.common_loading() : m.publication_delivery_retry()}
				</Button>
			</div>
		{:else if presentedState === 'ambiguous' && recoveryAction === 'reconcile'}
			<p class="mt-2 text-sm text-muted-foreground">{m.publication_delivery_reconcile()}</p>
		{:else if recoveryAction === 'manual_resolution'}
			{#if !reason}
				<p class="mt-2 text-sm text-muted-foreground">
					{m.publication_delivery_manual_resolution_help()}
				</p>
			{/if}
			{#if onEdit}
				<Button class="mt-3" variant="outline" onclick={() => onEdit(rendition.id)}>
					{m.publication_delivery_edit_retry()}
				</Button>
			{:else if onManualResolution}
				<Button class="mt-3" variant="outline" onclick={() => onManualResolution(rendition.id)}>
					{m.publication_delivery_review_destination()}
				</Button>
			{/if}
		{/if}
	</div>
	{#if externalURL}
		<Button
			href={externalURL}
			target="_blank"
			rel="noreferrer"
			variant="ghost"
			class="-my-1.5 shrink-0 text-muted-foreground"
		>
			{m.publication_view_on_platform({ platform: platformName })}
			<ThemeIcon role="external-link" class="ms-1.5 size-3.5" />
		</Button>
	{/if}
</article>
