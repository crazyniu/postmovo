<script lang="ts">
	// PostMovo fork: what the "Change your plan" dialog holds: the plans side by
	// side. Choosing one goes on in the dialog: to the payment, which starts
	// with the free trial while there is one, or to what changing a running
	// subscription costs. Where Paddle is not set up, the trial is claimed here
	// without a card, and a note says that plans are not on sale yet.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import Segmented from '../segmented.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { longDate, money, planBillingLine } from './billing.ts';
	import CancelSubscriptionDialog from './cancel-subscription-dialog.svelte';
	import PhoneStoreNotice from './phone-store-notice.svelte';
	import PlanCard from './plan-card.svelte';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { planFeatures } from './plan-features.ts';
	import { claimTrial, createPlanStanding, planName } from './plan-standing.svelte.ts';
	import {
		FREE_CHANNEL_LIMIT,
		X_LINK_PACK,
		fittingPlan,
		paidPlans,
		planPrice,
		type BillingCycle,
		type PaidPlanID
	} from './plans.ts';

	const PRICING_URL = 'https://postmovo.com/pricing';
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');

	// Back from the payment, the plans show the cycle that was picked before.
	let picked = $state(planDialog.step.kind === 'plans' ? planDialog.step.picked?.cycle : undefined);
	const cycle = $derived<BillingCycle>(picked ?? (plan.subscribed ? plan.cycle : 'monthly'));
	let notOnSale = $state(false);
	let canceling = $state(false);
	let claiming = $state(false);
	let failure = $state('');

	const fitting = $derived(fittingPlan(plan.usedChannels ?? 0, plan.members));
	// A customer sees their own plan stand out, everyone else the one that fits.
	const featured = $derived<PaidPlanID>((plan.subscribed && plan.offer?.id) || fitting);

	/** What the customer already has, so that there is nothing to choose. */
	function owned(id: PaidPlanID): boolean {
		if (plan.plan !== id || plan.trialEndsByItself) return false;
		return !plan.subscribed || plan.cycle === cycle;
	}

	function badge(id: PaidPlanID): string | undefined {
		if (plan.plan === id) {
			return plan.trialActive ? m.postmovo_plan_current_trial_badge() : m.settings_current_plan();
		}
		return id === fitting && !plan.subscribed ? m.common_recommended() : undefined;
	}

	function actionLabel(id: PaidPlanID): string {
		if (owned(id)) return m.settings_current_plan();
		if (!plan.subscribed) {
			return plan.trialAtCheckout
				? m.postmovo_plan_trial_start()
				: m.postmovo_plan_start_subscription();
		}
		if (plan.plan !== id) return m.postmovo_plan_switch({ plan: planName(id) });
		return cycle === 'yearly' ? m.postmovo_plan_pay_yearly() : m.postmovo_plan_pay_monthly();
	}

	function choose(id: PaidPlanID) {
		if (!plan.checkoutAvailable) {
			notOnSale = true;
			return;
		}
		planDialog.choose({ plan: id, cycle }, plan.subscribed ? 'review' : 'pay');
	}

	async function startTrial() {
		if (!workspace || claiming) return;
		claiming = true;
		failure = '';
		const sends = planDialog.waiting;
		try {
			await claimTrial(workspace.id);
			// What waited for a plan goes out now, and the page behind says so.
			if (sends) planDialog.open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_plan_trial_failed());
		} finally {
			claiming = false;
		}
	}
</script>

{#if workspace && plan.subscribed}
	<CancelSubscriptionDialog
		bind:open={canceling}
		workspaceId={workspace.id}
		plan={planName(plan.plan)}
		until={longDate(plan.renewsAt)}
		after={plan.planAfter}
	/>
{/if}

<div class="grid gap-6" data-testid="plans-panel">
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
		<p class="min-w-0 text-sm font-medium" data-testid="plan-status">
			{planDialog.waiting ? m.postmovo_plan_ready_to_send() : plan.statusLine}
		</p>
		<Segmented
			value={cycle}
			options={[
				{ value: 'monthly', label: m.postmovo_plan_pay_monthly() },
				{
					value: 'yearly',
					label: m.postmovo_plan_pay_yearly(),
					note: m.postmovo_plan_save_months()
				}
			]}
			label={m.checkout_billing_period()}
			onchange={(value) => (picked = value)}
		/>
	</div>

	{#if plan.loaded && !plan.enabled}
		<InlineNotice tone="info" message={m.postmovo_plan_no_limits()} />
	{/if}
	{#if plan.phoneStore}
		<PhoneStoreNotice store={plan.phoneStore} />
	{/if}
	{#if plan.trialWithoutCard}
		<section
			class="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-2xl border border-primary/30 bg-primary/5 p-4"
			data-testid="plan-trial-offer"
		>
			<div class="min-w-0 flex-1">
				<h3 class="font-semibold">
					{m.postmovo_plan_trial_offer_title({ plan: planName('team'), days: plan.trialDays })}
				</h3>
				<p class="mt-0.5 text-sm text-muted-foreground">{m.postmovo_plan_trial_offer_body()}</p>
			</div>
			{#if plan.canManage}
				<Button
					class="[@media(pointer:coarse)]:min-h-11"
					disabled={claiming}
					onclick={startTrial}
					data-testid="plan-trial-start">{m.postmovo_plan_trial_start()}</Button
				>
			{:else}
				<p class="text-sm text-muted-foreground">{m.postmovo_plan_trial_ask_admin()}</p>
			{/if}
		</section>
	{:else if plan.trialAtCheckout}
		<InlineNotice tone="info" message={m.postmovo_plan_trial_checkout({ days: plan.trialDays })} />
	{:else if plan.checkoutAvailable && plan.trialUsedChannel}
		<InlineNotice
			tone="info"
			message={m.postmovo_plan_trial_used({ channel: plan.trialUsedChannel })}
		/>
	{:else if plan.trialEndsByItself}
		<InlineNotice
			tone="info"
			message={m.postmovo_plan_trial_after({ count: FREE_CHANNEL_LIMIT })}
		/>
	{/if}
	{#if failure}
		<InlineNotice tone="error" message={failure} />
	{/if}
	{#if plan.loaded && plan.enabled && !plan.canManage}
		<InlineNotice tone="info" message={m.postmovo_plan_admin_buys()} />
	{/if}
	{#if notOnSale}
		<!-- On a phone the pressed key can be a screen further down. -->
		<div {@attach (node) => node.scrollIntoView({ block: 'nearest' })}>
			<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
		</div>
	{/if}

	<div class="grid gap-4 lg:grid-cols-3">
		{#each paidPlans as paid, index (paid.id)}
			{@const below = paidPlans[index - 1]}
			{@const current = plan.enabled && plan.plan === paid.id}
			{@const billed = planPrice(paid, cycle)}
			<PlanCard
				name={planName(paid.id)}
				price={cycle === 'yearly' ? Math.round(billed / 12) : billed}
				unit={m.settings_price_per_month()}
				line={planBillingLine(paid.channels, cycle, billed)}
				badge={badge(paid.id)}
				featured={paid.id === featured}
				lead={below && m.postmovo_plan_everything_in({ plan: planName(below.id) })}
				features={planFeatures[paid.id]}
				testid="plan-{paid.id}"
			>
				{#snippet action()}
					<!-- A phone's store sold the plan, so nothing is for sale here. -->
					{#if current || !plan.phoneStore}
						<Button
							class={[
								'min-h-10 w-full [@media(pointer:coarse)]:min-h-11',
								paid.id === featured &&
									'border-transparent bg-white text-[#3b0f8f] hover:bg-white/90 hover:text-[#3b0f8f]'
							]
								.filter(Boolean)
								.join(' ')}
							disabled={!plan.loaded ||
								!plan.canManage ||
								Boolean(plan.phoneStore) ||
								owned(paid.id)}
							onclick={() => choose(paid.id)}
							data-testid="plan-upgrade-{paid.id}">{actionLabel(paid.id)}</Button
						>
					{/if}
				{/snippet}
			</PlanCard>
		{/each}
	</div>
	<p class="text-center text-sm text-muted-foreground">
		{m.postmovo_x_links_extra({
			count: X_LINK_PACK.posts,
			price: money(X_LINK_PACK.price, 'USD')
		})}
	</p>
	<div class="flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-sm">
		<a
			class="font-medium text-primary underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
			href={PRICING_URL}
			target="_blank"
			rel="noreferrer">{m.postmovo_plan_compare()}</a
		>
		{#if plan.subscribed && !plan.endsAt && plan.canManage}
			<Button
				variant="link"
				class="h-auto p-0 text-muted-foreground"
				onclick={() => (canceling = true)}
				data-testid="plan-cancel">{m.settings_cancel_subscription()}</Button
			>
		{/if}
	</div>
</div>
