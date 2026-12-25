<script lang="ts">
	import type { Snippet } from 'svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { Spinner } from '@openpost/ui/components/spinner';
	import * as AlertDialog from '@openpost/ui/components/alert-dialog';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import {
		completeDestructiveAction,
		type DestructiveActionOutcome
	} from '#lib/destructive-action-outcome.ts';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		open?: boolean;
		title: string;
		description: string;
		confirmLabel?: string;
		cancelLabel?: string;
		/** A choice to make before confirming. */
		children?: Snippet;
		onConfirm: () => DestructiveActionOutcome | Promise<DestructiveActionOutcome>;
	}

	let {
		open = $bindable(false),
		title,
		description,
		confirmLabel = m.common_delete(),
		cancelLabel = m.common_cancel(),
		children,
		onConfirm
	}: Props = $props();

	let pending = $state(false);
	let failure = $state('');

	$effect(() => {
		if (!open) failure = '';
	});

	async function confirm() {
		if (pending) return;
		pending = true;
		failure = '';
		try {
			const outcome = await onConfirm();
			if (!outcome.ok) {
				failure = outcome.message || m.app_destructive_action_failed();
				return;
			}
			open = false;
			await completeDestructiveAction(outcome);
		} catch (error) {
			failure = toUserMessage(error, m.app_destructive_action_failed());
		} finally {
			pending = false;
		}
	}
</script>

<AlertDialog.Root bind:open busy={pending}>
	<AlertDialog.Content aria-busy={pending}>
		<AlertDialog.Header>
			<AlertDialog.Title>{title}</AlertDialog.Title>
			<AlertDialog.Description>{description}</AlertDialog.Description>
		</AlertDialog.Header>
		{@render children?.()}
		{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={pending}>{cancelLabel}</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" disabled={pending} onclick={confirm}>
				{#if pending}<Spinner />{/if}
				{confirmLabel}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
