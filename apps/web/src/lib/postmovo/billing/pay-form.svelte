<script lang="ts">
	// PostMovo fork: what something costs right now, tax included, and the button
	// that pays it with the plan's payment method. Every dialog that charges at
	// once shows it.
	import type { CreateQueryResult } from '@tanstack/svelte-query';
	import { Spinner } from '@openpost/ui/components/spinner';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { moneyFromSmallestUnit } from './billing.ts';
	import type { PlanCost } from './checkout.ts';
	import CostLine from './cost-line.svelte';

	interface Props {
		/** What is paid for. */
		item: string;
		/** When it is charged. */
		note: string;
		cost: CreateQueryResult<PlanCost>;
		/** Shown when the payment is refused without a reason. */
		refused: string;
		paying: boolean;
		onpay: () => Promise<void>;
		oncancel: () => void;
		testId: string;
	}
	let {
		item,
		note,
		cost,
		refused,
		paying = $bindable(),
		onpay,
		oncancel,
		testId
	}: Props = $props();

	const amount = $derived(
		cost.data ? moneyFromSmallestUnit(cost.data.total, cost.data.currency) : ''
	);
	let refusal = $state('');
	const failure = $derived(
		refusal || (cost.error ? toUserMessage(cost.error, m.postmovo_plan_preview_failed()) : '')
	);

	async function pay() {
		if (paying) return;
		paying = true;
		refusal = '';
		try {
			await onpay();
		} catch (cause) {
			// Without the server's own answer the money may have been taken.
			refusal =
				(errorStatus(cause) ?? 500) < 500
					? toUserMessage(cause, refused)
					: m.postmovo_pay_uncertain();
		} finally {
			paying = false;
		}
	}
</script>

<CostLine {item} {note} {amount} loading={!failure} {testId} />
{#if failure}
	<InlineNotice tone="error" message={failure}>
		{#snippet actions()}
			{#if !amount}
				<Button variant="outline" onclick={() => cost.refetch()}>{m.common_retry()}</Button>
			{/if}
		{/snippet}
	</InlineNotice>
{/if}
<Dialog.Footer>
	<Button variant="outline" class="w-full sm:w-auto" disabled={paying} onclick={oncancel}
		>{m.common_cancel()}</Button
	>
	<Button
		class="w-full sm:w-auto"
		disabled={!amount || paying}
		onclick={pay}
		data-testid="{testId}-pay"
	>
		{#if paying}<Spinner />{/if}
		{m.postmovo_pay_amount({ amount: amount || '…' })}</Button
	>
</Dialog.Footer>
