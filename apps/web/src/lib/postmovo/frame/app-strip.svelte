<script lang="ts" module>
	/** The strip's height, which the frame below it gives up. */
	export const appStripHeight = '2.75rem';
</script>

<script lang="ts">
	// PostMovo fork: one line above the whole app that says why posts do not go
	// out, with the button that mends it: a payment failed, the plan has ended or
	// a channel lost its sign-in. Closing it holds until something else breaks: for
	// channels a week, for the plan until the app reloads.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { TriangleAlert, X } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { showToast } from '#lib/toast.ts';
	import { openLink, paymentMethodURL } from '../billing/checkout.ts';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding, planName } from '../billing/plan-standing.svelte.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import { channelNeedsReconnect } from '../shell.ts';
	import { closeChannels, closedChannels } from './strip-closed.ts';

	interface Trouble {
		/** What is broken. Closing the strip hides exactly these. */
		about: string[];
		message: string;
		action: string;
		mend: () => void;
		/** Remembers in this browser that somebody closed it. */
		remember?: () => void;
	}

	let {
		workspaceId,
		canConnect,
		shown = $bindable(false)
	}: { workspaceId: string; canConnect: boolean; shown?: boolean } = $props();

	const plan = createPlanStanding(() => workspaceId);
	// The billing page says what is wrong with the plan itself.
	const onBilling = $derived(
		page.url.pathname === '/settings' && page.url.searchParams.get('tab') === 'plans'
	);
	const mendsPlan = $derived(plan.canManage && !onBilling);
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: canConnect
	}));
	const signedOut = $derived(canConnect ? (accounts.data ?? []).filter(channelNeedsReconnect) : []);
	const signedOutIds = $derived(signedOut.map((channel) => channel.id));

	async function updatePaymentMethod() {
		try {
			await openLink(() => paymentMethodURL(workspaceId));
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_billing_link_failed()), 'error');
		}
	}

	function reconnect() {
		if (signedOut.length === 1) connectDialog.reconnect(signedOut[0]);
		else void goto(resolveAppPath('/connections'));
	}

	// What stops the most comes first.
	const troubles = $derived.by(() => {
		const found: Trouble[] = [];
		if (mendsPlan && plan.subscribed && plan.pastDue) {
			found.push({
				about: [`payment ${workspaceId}`],
				message: m.postmovo_billing_past_due({ plan: planName(plan.plan) }),
				action: m.common_update_payment_method(),
				mend: updatePaymentMethod
			});
		}
		if (mendsPlan && plan.ended) {
			found.push({
				about: [`plan ${workspaceId}`],
				message: m.postmovo_plan_ended(),
				action: m.postmovo_plan_choose(),
				mend: () => planDialog.show()
			});
		}
		if (signedOut.length > 0) {
			found.push({
				about: signedOutIds,
				message:
					signedOut.length === 1
						? m.postmovo_publish_reconnect_banner({
								channel: destinationAccountLabel(signedOut[0])
							})
						: m.postmovo_frame_reconnect_many({ count: signedOut.length }),
				action: m.video_editor_gate_reconnect_cta(),
				mend: reconnect,
				remember: () => closeChannels(workspaceId, signedOutIds)
			});
		}
		return found;
	});
	let closed = $state.raw<ReadonlySet<string>>(new Set());
	// Before the channels are read nothing is known to be mended.
	const closedBefore = $derived(accounts.data ? closedChannels(workspaceId, signedOutIds) : []);
	const trouble = $derived(
		troubles.find(({ about }) =>
			about.some((thing) => !closed.has(thing) && !closedBefore.includes(thing))
		)
	);
	function close({ about, remember }: Trouble) {
		closed = new Set([...closed, ...about]);
		remember?.();
	}
	$effect.pre(() => {
		shown = trouble !== undefined;
		return () => {
			shown = false;
		};
	});
</script>

{#if trouble}
	<div
		role="status"
		class="hidden shrink-0 items-center gap-2 bg-destructive/15 px-3 text-sm text-foreground md:flex"
		style:height={appStripHeight}
		data-testid="app-strip"
	>
		<TriangleAlert class="size-4 shrink-0 text-destructive" aria-hidden="true" />
		<p class="min-w-0 flex-1 truncate">{trouble.message}</p>
		<Button variant="outline" onclick={trouble.mend}>{trouble.action}</Button>
		<Button
			variant="ghost"
			size="icon"
			aria-label={m.common_dismiss()}
			onclick={() => close(trouble)}
		>
			<X class="size-4" aria-hidden="true" />
		</Button>
	</div>
{/if}
