<script lang="ts">
	// PostMovo fork: what Buffer's "Change your plan" dialog holds. Prices are
	// per channel: the stepper sets how many channels and every card follows
	// it. The trial is claimed here, once. Choosing a plan goes on in the plan
	// dialog: to the payment, or to what changing a running subscription costs.
	// Where Paddle is not set up, a note says that plans are not on sale yet.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import Segmented from '../segmented.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { channelCount, planBillingLine } from './billing.ts';
	import CancelSubscriptionDialog from './cancel-subscription-dialog.svelte';
	import { MAX_CHANNELS } from './checkout.ts';
	import PhoneStoreNotice from './phone-store-notice.svelte';
	import PlanCard from './plan-card.svelte';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { planFeatures } from './plan-features.ts';
	import { claimTrial, createPlanStanding, planName } from './plan-standing.svelte.ts';
	import {
		FREE_CHANNEL_LIMIT,
		TRIAL_DAYS,
		paidPlans,
		planPrice,
		type BillingCycle,
		type PaidPlanID
	} from './plans.ts';

	const PRICING_URL = 'https://postmovo.com/pricing';
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');

	// Back from the payment, the plans show what was picked before.
	const earlier = planDialog.step.kind === 'plans' ? planDialog.step.picked : undefined;
	let channels = $state(earlier?.channels ?? FREE_CHANNEL_LIMIT);
	let cycle = $state<BillingCycle>(earlier?.cycle ?? 'monthly');
	let notOnSale = $state(false);
	let canceling = $state(false);
	let claiming = $state(false);
	let failure = $state('');
	let picked = Boolean(earlier);
	$effect(() => {
		const used = plan.paid ? plan.paidChannels : plan.usedChannels;
		if (picked || used === undefined) return;
		channels = Math.min(MAX_CHANNELS, Math.max(1, used));
		if (plan.paid) cycle = plan.cycle;
	});

	const status = $derived.by(() => {
		if (plan.trialActive) {
			return plan.trialDaysLeft > 1
				? m.postmovo_plan_current_trial({ days: plan.trialDaysLeft })
				: m.postmovo_plan_current_trial_one();
		}
		if (plan.paid) {
			return m.postmovo_plan_current_paid({
				plan: planName(plan.plan),
				channels: channelCount(plan.channelLimit ?? plan.paidChannels)
			});
		}
		return m.postmovo_plan_current_free({ count: FREE_CHANNEL_LIMIT });
	});

	function setChannels(next: number) {
		picked = true;
		channels = Math.min(MAX_CHANNELS, Math.max(1, next));
	}

	// A Team customer sees their own plan stand out, everyone else the usual start.
	const featured = $derived<PaidPlanID>(
		plan.subscribed && plan.plan === 'team' ? 'team' : 'essentials'
	);
	const locked = $derived(
		!plan.trialActive && plan.usedChannels !== undefined && channels < plan.usedChannels
	);
	const endsWithPeriod = $derived(
		plan.renewsAt
			? new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'long' }).format(
					new Date(plan.renewsAt)
				)
			: ''
	);

	/** The plan, channels and cycle the customer already pays for. */
	function isCurrentOrder(id: PaidPlanID): boolean {
		return (
			plan.subscribed && plan.plan === id && plan.paidChannels === channels && plan.cycle === cycle
		);
	}

	function actionLabel(id: PaidPlanID): string {
		if (isCurrentOrder(id) || (plan.paid && !plan.subscribed && plan.plan === id)) {
			return m.settings_current_plan();
		}
		if (!plan.subscribed) return m.postmovo_plan_start_subscription();
		return plan.plan === id
			? m.postmovo_plan_update()
			: m.postmovo_plan_switch({ plan: planName(id) });
	}

	function choose(id: PaidPlanID) {
		if (!plan.checkoutAvailable) {
			notOnSale = true;
			return;
		}
		planDialog.choose({ plan: id, channels, cycle }, plan.subscribed ? 'review' : 'pay');
	}

	async function startTrial() {
		if (!workspace || claiming) return;
		claiming = true;
		failure = '';
		try {
			await claimTrial(workspace.id);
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
		until={endsWithPeriod}
	/>
{/if}

<div class="grid gap-6" data-testid="plans-panel">
	<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
		<div class="min-w-0">
			<p class="text-sm font-medium" data-testid="plan-status">{status}</p>
			<p class="mt-0.5 text-sm text-muted-foreground">{m.postmovo_plan_customize()}</p>
		</div>
		<div class="flex flex-wrap items-center gap-3">
			<div
				class="flex h-9 items-center gap-1 rounded-lg border px-0.5 [@media(pointer:coarse)]:h-11"
				role="group"
				aria-label={m.postmovo_sidebar_channels()}
			>
				<Button
					size="icon-sm"
					variant="ghost"
					class="[@media(pointer:coarse)]:size-10"
					aria-label={m.postmovo_plan_fewer_channels()}
					disabled={channels <= 1}
					onclick={() => setChannels(channels - 1)}
					><ThemeIcon role="remove" class="size-4" /></Button
				>
				<span class="min-w-24 text-center text-sm font-medium tabular-nums" aria-live="polite"
					>{channelCount(channels)}</span
				>
				<Button
					size="icon-sm"
					variant="ghost"
					class="[@media(pointer:coarse)]:size-10"
					aria-label={m.postmovo_plan_more_channels()}
					disabled={channels >= MAX_CHANNELS}
					onclick={() => setChannels(channels + 1)}><ThemeIcon role="add" class="size-4" /></Button
				>
			</div>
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
				onchange={(value) => (cycle = value)}
			/>
		</div>
	</div>

	{#if plan.loaded && !plan.enabled}
		<InlineNotice tone="info" message={m.postmovo_plan_no_limits()} />
	{/if}
	{#if plan.phoneStore}
		<PhoneStoreNotice store={plan.phoneStore} />
	{/if}
	{#if plan.trialAvailable}
		<section
			class="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-2xl border border-primary/30 bg-primary/5 p-4"
			data-testid="plan-trial-offer"
		>
			<div class="min-w-0 flex-1">
				<h3 class="font-semibold">{m.postmovo_plan_trial_offer_title({ days: TRIAL_DAYS })}</h3>
				<p class="mt-0.5 text-sm text-muted-foreground">{m.postmovo_plan_trial_offer_body()}</p>
			</div>
			{#if plan.canManage}
				<Button
					variant="focal"
					class="[@media(pointer:coarse)]:min-h-11"
					disabled={claiming}
					onclick={startTrial}
					data-testid="plan-trial-start">{m.postmovo_plan_trial_start()}</Button
				>
			{:else}
				<p class="text-sm text-muted-foreground">{m.postmovo_plan_trial_ask_admin()}</p>
			{/if}
		</section>
	{:else if plan.trialActive}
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
	{:else if locked}
		<InlineNotice
			tone="info"
			message={m.postmovo_plan_fewer_than_used({
				used: plan.usedChannels ?? 0,
				count: channels
			})}
		/>
	{/if}
	{#if notOnSale}
		<!-- On a phone the pressed key can be a screen further down. -->
		<div {@attach (node) => node.scrollIntoView({ block: 'nearest' })}>
			<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
		</div>
	{/if}

	<!-- Below each other, the plans on sale come first. -->
	<div class="grid gap-4 *:first:max-lg:order-last lg:grid-cols-3">
		<PlanCard
			name={m.postmovo_plan_free()}
			price={0}
			unit={m.postmovo_plan_forever()}
			line={m.postmovo_plan_free_line({ count: FREE_CHANNEL_LIMIT })}
			features={planFeatures.free}
			testid="plan-free"
		>
			{#snippet action()}
				{#if plan.enabled && plan.plan === 'free'}
					<Button
						variant="outline"
						class="min-h-10 w-full [@media(pointer:coarse)]:min-h-11"
						disabled>{m.settings_current_plan()}</Button
					>
				{:else if plan.subscribed && !plan.endsAt && plan.canManage}
					<Button
						variant="outline"
						class="min-h-10 w-full [@media(pointer:coarse)]:min-h-11"
						onclick={() => (canceling = true)}
						data-testid="plan-cancel">{m.settings_cancel_subscription()}</Button
					>
				{:else if plan.trialActive}
					<Button
						variant="outline"
						class="min-h-10 w-full [@media(pointer:coarse)]:min-h-11"
						disabled>{m.postmovo_plan_after_trial()}</Button
					>
				{/if}
			{/snippet}
		</PlanCard>
		{#each paidPlans as paid (paid.id)}
			{@const current = plan.enabled && plan.plan === paid.id}
			{@const billed = planPrice(paid, channels, cycle)}
			<PlanCard
				name={planName(paid.id)}
				price={cycle === 'yearly' ? Math.round(billed / 12) : billed}
				unit={m.settings_price_per_month()}
				line={planBillingLine(channels, cycle, billed)}
				badge={current
					? plan.trialActive
						? m.postmovo_plan_current_trial_badge()
						: m.settings_current_plan()
					: paid.id === 'essentials'
						? m.common_recommended()
						: undefined}
				featured={paid.id === featured}
				lead={paid.id === 'essentials'
					? m.postmovo_plan_everything_free()
					: m.postmovo_plan_everything_essentials()}
				features={planFeatures[paid.id]}
				testid="plan-{paid.id}"
			>
				{#snippet action()}
					<!-- A phone's store sold the plan, so nothing is for sale here. -->
					{#if current || !plan.phoneStore}
						<Button
							variant={paid.id === featured ? 'outline' : 'focal'}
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
								isCurrentOrder(paid.id) ||
								(current && plan.paid && !plan.subscribed)}
							onclick={() => choose(paid.id)}
							data-testid="plan-upgrade-{paid.id}">{actionLabel(paid.id)}</Button
						>
					{/if}
				{/snippet}
			</PlanCard>
		{/each}
	</div>
	<p class="text-center text-sm">
		<a
			class="font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			href={PRICING_URL}
			target="_blank"
			rel="noreferrer">{m.postmovo_plan_compare()}</a
		>
	</p>
</div>
