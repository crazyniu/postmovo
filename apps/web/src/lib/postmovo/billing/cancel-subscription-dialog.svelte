<script lang="ts">
	// PostMovo fork: ends the subscription with the paid period.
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
	}
	let { open = $bindable(), workspaceId, plan, until }: Props = $props();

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
	description={m.postmovo_billing_cancel_body({ plan, date: until, count: FREE_CHANNEL_LIMIT })}
	confirmLabel={m.settings_cancel_subscription()}
	cancelLabel={m.postmovo_billing_keep()}
	onConfirm={cancel}
/>
