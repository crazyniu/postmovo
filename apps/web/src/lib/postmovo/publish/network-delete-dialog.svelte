<script lang="ts">
	// PostMovo fork: confirms deleting a sent post from its network (#108). It
	// names the network and the account, shows which post goes, and waits for
	// the network's answer: the dialog closes when the post is gone, keeps the
	// network's reason when it isn't, and asks to reconnect when the account
	// lacks the permission.
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { completeDestructiveAction } from '#lib/destructive-action-outcome.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import { excerptText, renditionTitle } from './post-title.ts';
	import { deleteFromNetwork } from './network-deletion.ts';
	import type { Publication, Rendition } from './queue.ts';

	let {
		open = $bindable(false),
		publication,
		rendition,
		channelName,
		when,
		onDeleted,
		onReconnect
	}: {
		open?: boolean;
		publication: Publication | null;
		rendition: Rendition | null;
		channelName: string;
		/** When the post went out, as the page formats times. */
		when: string;
		onDeleted: () => void;
		/** Opens the network's sign-in for this account; absent when the viewer can't connect. */
		onReconnect?: () => void;
	} = $props();

	let pending = $state(false);
	let failure = $state('');
	let reconnect = $state(false);

	const network = $derived(rendition ? getPlatformName(rendition.platform) : '');
	const summary = $derived(
		publication && rendition
			? renditionTitle(rendition) || excerptText(publication, rendition) || m.common_untitled_post()
			: ''
	);

	$effect(() => {
		if (!open) {
			failure = '';
			reconnect = false;
			return;
		}
		reconnect = Boolean(rendition?.network_deletion?.reconnect_required);
	});

	async function confirm() {
		if (pending || !publication || !rendition) return;
		pending = true;
		failure = '';
		try {
			const outcome = await deleteFromNetwork({
				workspaceId: publication.workspace_id,
				publicationId: publication.id,
				accountId: rendition.social_account_id
			});
			if (outcome.kind === 'reconnect') {
				reconnect = true;
				return;
			}
			if (outcome.kind === 'failed') {
				failure = outcome.message;
				return;
			}
			open = false;
			onDeleted();
			await completeDestructiveAction({
				ok: true,
				successMessage: m.postmovo_deleted_from_network({ network })
			});
		} finally {
			pending = false;
		}
	}

	function startReconnect() {
		open = false;
		onReconnect?.();
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		aria-busy={pending}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		showCloseButton={false}
		class="sm:max-w-md"
		data-testid="network-delete-dialog"
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_delete_from_network_title({ network })}</Dialog.Title>
			<Dialog.Description
				>{m.postmovo_delete_from_network_body({ account: channelName })}</Dialog.Description
			>
		</Dialog.Header>
		<div class="rounded-lg border bg-muted/30 px-3 py-2.5 text-sm">
			<p dir="auto" class="line-clamp-2 font-medium break-words">{summary}</p>
			<p class="mt-0.5 truncate text-xs text-muted-foreground">
				{channelName} · {network} · {when}
			</p>
		</div>
		{#if reconnect}
			<InlineNotice
				tone="warning"
				message={m.postmovo_delete_from_network_reconnect({ network, account: channelName })}
			/>
		{:else if failure}
			<InlineNotice tone="error" message={failure} />
		{:else}
			<p class="text-sm text-muted-foreground">{m.postmovo_delete_from_network_kept()}</p>
		{/if}
		<Dialog.Footer>
			<Button
				variant="outline"
				class="w-full sm:w-auto"
				disabled={pending}
				onclick={() => (open = false)}>{m.common_cancel()}</Button
			>
			{#if reconnect}
				{#if onReconnect}
					<Button variant="focal" class="w-full sm:w-auto" onclick={startReconnect}
						>{m.postmovo_reconnect_network({ network })}</Button
					>
				{/if}
			{:else}
				<Button variant="destructive" class="w-full sm:w-auto" disabled={pending} onclick={confirm}>
					{#if pending}<ProtectedIcon
							icon="loading"
							class="size-4 animate-spin motion-reduce:animate-none"
						/>{/if}
					{m.postmovo_delete_from_network({ network })}
				</Button>
			{/if}
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
