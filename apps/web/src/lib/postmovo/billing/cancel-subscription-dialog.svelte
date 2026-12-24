<script lang="ts">
	// PostMovo fork: ends the subscription with the paid period, or with the trial.
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { cancelPlan } from './checkout.ts';
	import { FREE_CHANNEL_LIMIT } from './plans.ts';

	interface Props {
		open: boolean;
		workspaceId: string;
		plan: string;
		/** When the paid period ends, as shown. */
		until: string;
		/** What the organization has after that. */
		after: 'none' | 'free';
	}
	let { open = $bindable(), workspaceId, plan, until, after }: Props = $props();
	const description = $derived(
		after === 'free'
			? m.postmovo_billing_cancel_body({ plan, date: until, count: FREE_CHANNEL_LIMIT })
			: m.postmovo_billing_cancel_body_none({ plan, date: until })
	);

	async function cancel() {
		try {
			await cancelPlan(workspaceId);
			return { ok: true as const };
		} catch (cause) {
			return {
				ok: false as const,
				message: toUserMessage(cause, m.postmovo_billing_cancel_failed())
			};
		}
	}
</script>

<DestructiveConfirmDialog
	bind:open
	title={m.postmovo_billing_cancel_title()}
	{description}
	confirmLabel={m.settings_cancel_subscription()}
	cancelLabel={m.postmovo_billing_keep()}
	onConfirm={cancel}
/>
