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
	import { channelCount } from './billing.ts';
	import {
		changePlan,
		formatSmallestUnit,
		previewChange,
		type PlanChange,
		type PlanOrder
	} from './checkout.ts';
	import { planName } from './plan-standing.svelte.ts';

	interface Props {
		workspaceId: string;
		order: PlanOrder;
		onBack: () => void;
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

	const money = (value: number) => formatSmallestUnit(value, change?.currency ?? 'USD');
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

<section class="mx-auto grid w-full max-w-md gap-5" data-testid="plan-change-review">
	<div>
		<h3 class="text-base font-semibold">{m.postmovo_plan_review_title()}</h3>
		<p class="mt-1 text-sm text-muted-foreground">
			{m.postmovo_plan_summary({
				plan: planName(order.plan),
				channels: channelCount(order.channels)
			})}
		</p>
	</div>
	{#if change}
		<dl class="divide-y rounded-xl border text-sm">
			<div class="flex items-baseline justify-between gap-4 p-4">
				<dt class="font-medium">{m.postmovo_plan_due_now()}</dt>
				<dd class="text-xl font-semibold tabular-nums" data-testid="plan-change-due">
					{money(change.due_now)}
				</dd>
			</div>
			{#if change.credit > 0}
				<div class="flex items-baseline justify-between gap-4 p-4">
					<dt>{m.postmovo_plan_credit()}</dt>
					<dd class="tabular-nums">{money(change.credit)}</dd>
				</div>
			{/if}
			<div class="flex items-baseline justify-between gap-4 p-4">
				<dt>
					{order.cycle === 'yearly' ? m.postmovo_plan_each_year() : m.postmovo_plan_each_month()}
				</dt>
				<dd class="tabular-nums">{money(change.renewal)}</dd>
			</div>
		</dl>
		{#if nextPayment}<p class="text-sm text-muted-foreground">{nextPayment}</p>{/if}
	{:else if !failure}
		<Skeleton class="h-36 rounded-xl" />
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
	<div class="flex justify-end gap-2">
		<Button
			variant="outline"
			class="[@media(pointer:coarse)]:min-h-11"
			disabled={changing}
			onclick={onBack}>{m.common_back()}</Button
		>
		<Button
			variant="focal"
			class="[@media(pointer:coarse)]:min-h-11"
			disabled={!change || changing}
			onclick={confirm}
			data-testid="plan-change-confirm"
			>{change && change.due_now > 0
				? m.postmovo_plan_confirm_pay()
				: m.settings_instance_change_plan()}</Button
		>
	</div>
</section>
