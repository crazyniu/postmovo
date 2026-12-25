<script lang="ts">
	// What can be done about one network of a post: try again, sign in again,
	// approve its video, or how its deletion from the network stands.
	import { Button } from '@openpost/ui/components/button';
	import { Spinner } from '@openpost/ui/components/spinner';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { deliveryNeedsEdit, deliveryRecoveryAction } from '#lib/delivery-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import { reconnectAction } from '../channels/reconnect.ts';
	import { networkPresence } from './network-deletion.ts';
	import type { PostCommands } from './post-commands.svelte.ts';
	import { awaitsVideoApproval } from './post-views.ts';
	import type { Publication, Rendition } from './queue.ts';
	import VideoApproval from './video-approval.svelte';

	let {
		publication,
		rendition,
		account,
		commands,
		canEdit,
		formatDateTime
	}: {
		publication: Publication;
		rendition: Rendition;
		account: SocialAccount | undefined;
		commands: PostCommands;
		canEdit: boolean;
		formatDateTime: (at: string | undefined) => string;
	} = $props();

	const network = $derived(getPlatformName(rendition.platform));
	const recovery = $derived(deliveryRecoveryAction(rendition.delivery, rendition.status));
	const presence = $derived(networkPresence(rendition));
	const signIn = $derived(reconnectAction(account));
	const needsEdit = $derived(
		recovery === 'manual_resolution' || (recovery === 'retry' && deliveryNeedsEdit(rendition))
	);
	const at = $derived(rendition.network_deletion?.at);
</script>

{#if rendition.status === 'failed'}
	{#if recovery === 'reconcile'}
		<p class="text-muted-foreground">
			<span class="text-foreground">{m.postmovo_publish_checking({ platform: network })}</span>
			{m.postmovo_publish_checking_hint({ platform: network })}
		</p>
	{:else if canEdit && !triesAgain(rendition)}
		{#if recovery === 'manual_resolution' && !rendition.error_message}
			<p class="text-muted-foreground">{m.publication_delivery_manual_resolution_help()}</p>
		{/if}
		{#if signIn || needsEdit || recovery === 'retry'}
			<div class="flex flex-wrap gap-2">
				{#if signIn}
					<Button onclick={signIn}>{m.postmovo_publish_reconnect_channel()}</Button>
				{/if}
				{#if needsEdit}
					<Button
						variant="outline"
						onclick={() => void commands.editAndRetry(publication, rendition)}
						>{m.publication_delivery_edit_retry()}</Button
					>
				{:else if recovery === 'retry'}
					<!-- After signing in again the same post can go out. -->
					<Button
						variant="outline"
						disabled={commands.busy !== ''}
						onclick={() => void commands.retry(publication, rendition)}
						>{m.publication_delivery_retry()}</Button
					>
				{/if}
			</div>
		{/if}
	{/if}
{:else if awaitsVideoApproval(rendition)}
	{#if canEdit}<VideoApproval {publication} {rendition} />{/if}
{:else if presence !== 'live'}
	<p class="flex items-center gap-1.5 text-muted-foreground" data-testid="network-presence">
		{#if presence === 'deleting'}
			<Spinner class="size-3.5" />{m.postmovo_deleting_from_network({ network })}
		{:else if presence === 'deleted'}
			{at
				? m.postmovo_deleted_from_network_at({ network, time: formatDateTime(at) })
				: m.postmovo_deleted_from_network({ network })}
		{:else}
			{m.postmovo_gone_from_network({ network, date: formatDateTime(at) })}
		{/if}
	</p>
{/if}
