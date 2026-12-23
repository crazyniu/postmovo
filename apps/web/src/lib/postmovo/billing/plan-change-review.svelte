<script lang="ts">
	// PostMovo fork: what a plan change costs, before it is paid. The amounts
	// come from Paddle, with the rest of the paid period already deducted.
	import { onMount } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { channelCount, moneyFromSmallestUnit } from './billing.ts';
	import { changePlan, previewChange, type PlanChange, type PlanOrder } from './checkout.ts';
	import PlanOrderPanel from './plan-order-panel.svelte';
	import { planName } from './plan-standing.svelte.ts';

	interface Props {
		workspaceId: string;
		order: PlanOrder;
		onBack: (order: PlanOrder) => void;
		onDone: () => void;
	}
	let { workspaceId, order, onBack, onDone }: Props = $props();

	let change = $state.raw<PlanChange | null>(null);
	let changing = $state(false);
	let failure = $state('');

	async function load() {
		failure = '';
		try {
			change = await previewChange(workspaceId, order);
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_plan_preview_failed());
		}
	}
	onMount(load);

	async function confirm() {
		if (changing) return;
		changing = true;
		failure = '';
		try {
			await changePlan(workspaceId, order);
			showToast(
				m.postmovo_plan_current_paid({
					plan: planName(order.plan),
					channels: channelCount(order.channels)
				}),
				'success'
			);
			onDone();
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_plan_change_failed());
		} finally {
			changing = false;
		}
	}

	const amount = (value: number) => moneyFromSmallestUnit(value, change?.currency ?? 'USD');
	const nextPayment = $derived(
		change?.renews_at
			? m.postmovo_plan_next_payment({
					date: new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'long' }).format(
						new Date(change.renews_at)
					)
				})
			: ''
	);
</script>

<div class="grid min-w-0 md:grid-cols-[21.5rem_minmax(0,1fr)]" data-testid="plan-change-review">
	<PlanOrderPanel
		title={m.postmovo_plan_named({ plan: planName(order.plan) })}
		{order}
		place="dialog"
		locked={changing}
		onBack={() => onBack(order)}
	/>
	<section class="flex min-w-0 flex-col gap-5 p-5 sm:p-7">
		<h2 class="text-lg font-semibold tracking-tight">{m.postmovo_plan_review_title()}</h2>
		{#if change}
			<dl class="divide-y rounded-2xl border text-sm">
				<div class="flex items-baseline justify-between gap-4 p-4">
					<dt class="font-medium">{m.postmovo_plan_due_now()}</dt>
					<dd class="text-2xl font-bold tabular-nums" data-testid="plan-change-due">
						{amount(change.due_now)}
					</dd>
				</div>
				{#if change.credit > 0}
					<div class="flex items-baseline justify-between gap-4 p-4">
						<dt>{m.postmovo_plan_credit()}</dt>
						<dd class="tabular-nums">{amount(change.credit)}</dd>
					</div>
				{/if}
				<div class="flex items-baseline justify-between gap-4 p-4">
					<dt>
						{order.cycle === 'yearly' ? m.postmovo_plan_each_year() : m.postmovo_plan_each_month()}
					</dt>
					<dd class="tabular-nums">{amount(change.renewal)}</dd>
				</div>
			</dl>
			{#if nextPayment}<p class="text-sm text-muted-foreground">{nextPayment}</p>{/if}
		{:else if !failure}
			<Skeleton class="h-40 rounded-2xl" />
		{/if}
		{#if failure}
			<InlineNotice tone="error" message={failure}>
				{#snippet actions()}
					{#if !change}
						<Button variant="outline" size="sm" onclick={load}>{m.common_retry()}</Button>
					{/if}
				{/snippet}
			</InlineNotice>
		{/if}
		<Button
			variant="focal"
			class="mt-auto min-h-11 w-full text-sm"
			disabled={!change || changing}
			onclick={confirm}
			data-testid="plan-change-confirm"
			>{change && change.due_now > 0
				? m.postmovo_plan_confirm_pay()
				: m.settings_instance_change_plan()}</Button
		>
	</section>
</div>
