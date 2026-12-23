<script lang="ts">
	// PostMovo fork: what Buffer's "Change your plan" dialog holds. Prices are
	// per channel: the stepper sets how many channels and every card follows
	// it. The trial is claimed here, once. A first subscription is paid on the
	// Subscribe page; changing one is reviewed and confirmed right here. Where
	// Paddle is not set up, the buttons say that plans are not on sale yet.
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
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
	import { MAX_CHANNELS, subscribePath, type PlanOrder } from './checkout.ts';
	import PlanChangeReview from './plan-change-review.svelte';
	import { claimTrial, createPlanStanding, planName } from './plan-standing.svelte.ts';
	import {
		FREE_CHANNEL_LIMIT,
		TRIAL_DAYS,
		paidPlans,
		planPrice,
		type BillingCycle,
		type PaidPlanID
	} from './plans.ts';

	let { onNavigate }: { onNavigate?: () => void } = $props();

	const PRICING_URL = 'https://postmovo.com/pricing';
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');

	let channels = $state(FREE_CHANNEL_LIMIT);
	let cycle = $state<BillingCycle>('monthly');
	let notOnSale = $state(false);
	let reviewing = $state.raw<PlanOrder | null>(null);
	let canceling = $state(false);
	let claiming = $state(false);
	let failure = $state('');
	let picked = false;
	$effect(() => {
		const used = plan.paid ? plan.paidChannels : plan.usedChannels;
		if (picked || used === undefined) return;
		channels = Math.min(MAX_CHANNELS, Math.max(1, used));
		if (plan.paid) cycle = plan.cycle;
	});

	const features = {
		free: [
			m.postmovo_plan_feature_free_channels,
			m.postmovo_plan_feature_scheduling,
			m.postmovo_plan_feature_free_posts,
			m.postmovo_plan_feature_free_thread,
			m.postmovo_plan_feature_free_ideas,
			m.postmovo_plan_feature_free_user,
			m.postmovo_plan_feature_free_api,
			m.postmovo_nav_insights,
			m.postmovo_plan_feature_community
		],
		essentials: [
			m.postmovo_plan_feature_any_channels,
			m.postmovo_plan_feature_x,
			m.postmovo_plan_feature_unlimited_posts,
			m.postmovo_plan_feature_unlimited_ideas,
			m.postmovo_groups_title,
			m.postmovo_plan_feature_essentials_api
		],
		team: [
			m.postmovo_plan_feature_members,
			m.postmovo_plan_feature_access,
			m.postmovo_plan_feature_approval,
			m.postmovo_plan_feature_workspaces,
			m.postmovo_plan_feature_team_api
		]
	} satisfies Record<'free' | PaidPlanID, (() => string)[]>;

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
		const order = { plan: id, channels, cycle };
		if (plan.subscribed) {
			reviewing = order;
			return;
		}
		onNavigate?.();
		void goto(resolveAppPath(subscribePath(order)));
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

{#if reviewing && workspace}
	<PlanChangeReview
		workspaceId={workspace.id}
		order={reviewing}
		onBack={() => (reviewing = null)}
		onDone={() => {
			reviewing = null;
			onNavigate?.();
		}}
	/>
{:else}
	{@render plans()}
{/if}
{#if workspace && plan.subscribed}
	<CancelSubscriptionDialog
		bind:open={canceling}
		workspaceId={workspace.id}
		plan={planName(plan.plan)}
		until={endsWithPeriod}
	/>
{/if}

{#snippet plans()}
	<div class="grid gap-6" data-testid="plans-panel">
		<div class="flex flex-wrap items-start gap-4">
			<div class="min-w-0 flex-1 basis-full sm:basis-0">
				<p class="text-sm font-medium" data-testid="plan-status">{status}</p>
				<p class="text-sm text-muted-foreground">{m.postmovo_plan_customize()}</p>
			</div>
			<div
				class="flex h-9 items-center gap-1 rounded-lg border px-0.5 [@media(pointer:coarse)]:h-auto"
				role="group"
				aria-label={m.postmovo_sidebar_channels()}
			>
				<Button
					size="icon-sm"
					variant="ghost"
					class="[@media(pointer:coarse)]:size-11"
					aria-label={m.postmovo_plan_fewer_channels()}
					disabled={channels <= 1}
					onclick={() => setChannels(channels - 1)}
					><ThemeIcon role="remove" class="size-4" /></Button
				>
				<span class="min-w-24 text-center text-sm tabular-nums" aria-live="polite"
					>{channelCount(channels)}</span
				>
				<Button
					size="icon-sm"
					variant="ghost"
					class="[@media(pointer:coarse)]:size-11"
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

		{#if plan.loaded && !plan.enabled}
			<InlineNotice tone="info" message={m.postmovo_plan_no_limits()} />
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
			<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
		{/if}

		<div class="grid gap-4 lg:grid-cols-3">
			<section class="relative flex flex-col rounded-2xl border p-5" data-testid="plan-free">
				{#if plan.enabled && plan.plan === 'free'}
					<span
						class="absolute start-5 -top-2.5 rounded-full bg-foreground px-2.5 py-0.5 text-xs font-semibold text-background"
						>{m.settings_current_plan()}</span
					>
				{/if}
				<h3 class="font-semibold">{m.postmovo_plan_free()}</h3>
				<p class="mt-3 text-3xl font-semibold">
					$0<span class="ms-1 text-sm font-normal text-muted-foreground"
						>{m.postmovo_plan_forever()}</span
					>
				</p>
				<p class="mt-1 text-sm text-muted-foreground lg:min-h-10">
					{m.postmovo_plan_free_line({ count: FREE_CHANNEL_LIMIT })}
				</p>
				<!-- Beside the paid plans an empty row keeps the three lists level. -->
				<div class="mt-4 flex items-center lg:min-h-9 lg:[@media(pointer:coarse)]:min-h-11">
					{#if plan.enabled && plan.plan === 'free'}
						<Button variant="outline" class="w-full [@media(pointer:coarse)]:min-h-11" disabled
							>{m.settings_current_plan()}</Button
						>
					{:else if plan.subscribed && !plan.endsAt && plan.canManage}
						<Button
							variant="outline"
							class="w-full [@media(pointer:coarse)]:min-h-11"
							onclick={() => (canceling = true)}
							data-testid="plan-cancel">{m.settings_cancel_subscription()}</Button
						>
					{/if}
				</div>
				<ul class="mt-4 grid gap-2 text-sm">
					{#each features.free as feature (feature)}
						<li class="flex gap-2">
							<ThemeIcon
								role="check"
								class="mt-0.5 size-4 shrink-0 text-success-foreground"
							/>{feature()}
						</li>
					{/each}
				</ul>
			</section>
			{#each paidPlans as paid (paid.id)}
				{@const current = plan.enabled && plan.plan === paid.id}
				{@const recommended = paid.id === 'essentials'}
				{@const billed = planPrice(paid, channels, cycle)}
				{@const perMonth = cycle === 'yearly' ? Math.round(billed / 12) : billed}
				<section
					class={[
						'relative flex flex-col rounded-2xl border p-5',
						recommended ? 'border-primary ring-1 ring-primary' : ''
					]}
					data-testid="plan-{paid.id}"
				>
					{#if current || recommended}
						<span
							class={[
								'absolute start-5 -top-2.5 rounded-full px-2.5 py-0.5 text-xs font-semibold',
								current ? 'bg-foreground text-background' : 'bg-primary text-primary-foreground'
							]}
							>{current
								? plan.trialActive
									? m.postmovo_plan_current_trial_badge()
									: m.settings_current_plan()
								: m.common_recommended()}</span
						>
					{/if}
					<h3 class="font-semibold">{planName(paid.id)}</h3>
					<p class="mt-3 text-3xl font-semibold" data-testid="plan-price-{paid.id}">
						${perMonth}<span class="ms-1 text-sm font-normal text-muted-foreground"
							>{m.settings_price_per_month()}</span
						>
					</p>
					<p class="mt-1 min-h-10 text-sm text-muted-foreground">
						{planBillingLine(channels, cycle, billed)}
					</p>
					<Button
						variant={recommended ? 'focal' : 'outline'}
						class="mt-4 w-full [@media(pointer:coarse)]:min-h-11"
						disabled={!plan.loaded ||
							!plan.canManage ||
							isCurrentOrder(paid.id) ||
							(current && plan.paid && !plan.subscribed)}
						onclick={() => choose(paid.id)}
						data-testid="plan-upgrade-{paid.id}">{actionLabel(paid.id)}</Button
					>
					<p class="mt-4 text-xs font-medium text-muted-foreground">
						{paid.id === 'essentials'
							? m.postmovo_plan_everything_free()
							: m.postmovo_plan_everything_essentials()}
					</p>
					<ul class="mt-2 grid gap-2 text-sm">
						{#each features[paid.id] as feature (feature)}
							<li class="flex gap-2">
								<ThemeIcon
									role="check"
									class="mt-0.5 size-4 shrink-0 text-success-foreground"
								/>{feature()}
							</li>
						{/each}
					</ul>
				</section>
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
{/snippet}
