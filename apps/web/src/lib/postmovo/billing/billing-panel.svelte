<script lang="ts">
	// PostMovo fork: Settings › Plans and billing, after Buffer's Billing page:
	// the plan in a card of rows, where invoices go, and the invoices. Changing
	// the plan opens the "Change your plan" dialog instead of another page. The
	// payment method is changed on Paddle's page.
	import { CreditCard, LayoutGrid, Layers, ShoppingCart, Sparkles, Users } from '@lucide/svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import {
		claimTrial,
		createPlanStanding,
		planName,
		setBillingEmail
	} from './plan-standing.svelte.ts';
	import { FREE_CHANNEL_LIMIT, TRIAL_DAYS, paidPlans, planPrice } from './plans.ts';
	import { billingEmailChanged, channelCount, planBillingLine } from './billing.ts';
	import CancelSubscriptionDialog from './cancel-subscription-dialog.svelte';
	import { keepPlan, openLink, paymentMethodURL } from './checkout.ts';
	import InvoiceList from './invoice-list.svelte';
	import PhoneStoreNotice from './phone-store-notice.svelte';
	import { SUPPORT_URL } from '../support.ts';

	const PRICING_URL = 'https://postmovo.com/pricing';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');

	function longDate(value: string | undefined): string {
		if (!value) return '';
		return new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'long' }).format(new Date(value));
	}
	const trialEnds = $derived(longDate(plan.trialEndsAt));
	const periodLine = $derived.by(() => {
		if (plan.endsAt) return m.postmovo_billing_ends({ date: longDate(plan.endsAt) });
		if (plan.renewsAt && !plan.pastDue) {
			return m.postmovo_billing_renews({ date: longDate(plan.renewsAt) });
		}
		return '';
	});
	const planLine = $derived.by(() => {
		if (plan.trialActive) return m.postmovo_billing_trial_ends({ date: trialEnds });
		const paid = paidPlans.find((candidate) => candidate.id === plan.plan);
		if (!plan.paid || !paid) return m.postmovo_billing_free_forever();
		return planBillingLine(
			plan.paidChannels,
			plan.cycle,
			planPrice(paid, plan.paidChannels, plan.cycle)
		);
	});
	const channelsLine = $derived.by(() => {
		const used = plan.usedChannels ?? 0;
		if (plan.channelLimit === undefined) {
			return m.postmovo_billing_channels_unlimited({ channels: channelCount(used) });
		}
		return m.postmovo_usage_title({ used, limit: plan.channelLimit });
	});
	const usersLine = $derived(
		plan.memberLimit === undefined
			? m.postmovo_billing_users_unlimited({ used: plan.members })
			: m.postmovo_billing_users_count({ used: plan.members, limit: plan.memberLimit })
	);

	let claiming = $state(false);
	let failure = $state('');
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

	let canceling = $state(false);
	let working = $state(false);
	async function run(action: () => Promise<void>, fallback: string) {
		if (working) return;
		working = true;
		failure = '';
		try {
			await action();
		} catch (cause) {
			failure = toUserMessage(cause, fallback);
		} finally {
			working = false;
		}
	}
	const keep = () =>
		run(async () => {
			await keepPlan(workspace?.id ?? '');
			showToast(m.postmovo_billing_kept(), 'success');
		}, m.postmovo_billing_keep_failed());
	const updatePaymentMethod = () =>
		run(
			() => openLink(() => paymentMethodURL(workspace?.id ?? '')),
			m.postmovo_billing_link_failed()
		);

	// The field follows the stored address until the person types.
	let emailDraft = $state<string | undefined>(undefined);
	const email = $derived(emailDraft ?? plan.billingEmail);
	const emailDirty = $derived(billingEmailChanged(email, plan.billingEmail));
	let savingEmail = $state(false);
	let emailFailure = $state('');
	async function saveEmail(event: SubmitEvent) {
		event.preventDefault();
		if (!workspace || savingEmail || !emailDirty) return;
		savingEmail = true;
		emailFailure = '';
		try {
			await setBillingEmail(workspace.id, email.trim());
			emailDraft = undefined;
			showToast(m.postmovo_billing_email_saved(), 'success');
		} catch (cause) {
			emailFailure = toUserMessage(cause, m.postmovo_billing_email_failed());
		} finally {
			savingEmail = false;
		}
	}
</script>

{#snippet mark(Icon: typeof Layers)}
	<span
		class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
		aria-hidden="true"><Icon class="size-5" /></span
	>
{/snippet}

<div class="flex flex-col gap-8" data-testid="billing-panel">
	{#if plan.loaded && !plan.enabled}
		<InlineNotice tone="info" message={m.postmovo_plan_no_limits()} />
	{:else if plan.failed}
		<InlineNotice tone="error" message={m.postmovo_plan_load_failed()} />
	{:else if !plan.loaded}
		<!-- Until the plan arrives, say nothing: a paid workspace must not read "Free". -->
		<Skeleton class="h-64 rounded-xl" />
	{:else}
		<section aria-labelledby="billing-plan">
			<div class="mb-3 flex items-center gap-2">
				<h2 id="billing-plan" class="min-w-0 flex-1 text-base font-semibold">
					{m.purchase_choice_heading()}
				</h2>
				{#if !plan.phoneStore}
					<Button
						variant="outline"
						class="[@media(pointer:coarse)]:min-h-11"
						onclick={() => planDialog.show()}
						data-testid="billing-change-plan">{m.settings_instance_change_plan()}</Button
					>
				{/if}
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="outline"
								size="icon"
								class="[@media(pointer:coarse)]:size-11"
								aria-label={m.postmovo_billing_more()}
								data-testid="billing-more"
								><ThemeIcon role="more-horizontal" class="size-4" /></Button
							>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content align="end">
						<DropdownMenu.Item>
							{#snippet child({ props })}
								<a {...props} href={PRICING_URL} target="_blank" rel="noreferrer"
									>{m.postmovo_plan_compare()}</a
								>
							{/snippet}
						</DropdownMenu.Item>
						<DropdownMenu.Item>
							{#snippet child({ props })}
								<a {...props} href={SUPPORT_URL}>{m.app_error_support()}</a>
							{/snippet}
						</DropdownMenu.Item>
						{#if plan.subscribed && plan.canManage && !plan.endsAt}
							<DropdownMenu.Separator />
							<DropdownMenu.Item
								variant="destructive"
								onSelect={() => (canceling = true)}
								data-testid="billing-cancel">{m.settings_cancel_subscription()}</DropdownMenu.Item
							>
						{/if}
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</div>

			{#if plan.phoneStore}
				<PhoneStoreNotice store={plan.phoneStore} class="mb-3" />
			{/if}
			{#if plan.pastDue}
				<InlineNotice
					tone="error"
					message={m.postmovo_billing_past_due({ plan: planName(plan.plan) })}
					class="mb-3"
				>
					{#snippet actions()}
						{#if plan.canManage && plan.subscribed}
							<Button variant="outline" size="sm" disabled={working} onclick={updatePaymentMethod}
								>{m.common_update_payment_method()}</Button
							>
						{/if}
					{/snippet}
				</InlineNotice>
			{/if}
			<div class="divide-y rounded-xl border" data-testid="billing-plan-card">
				<div class="flex items-center gap-4 p-4">
					{@render mark(Layers)}
					<div class="min-w-0 flex-1">
						<h3 class="flex flex-wrap items-center gap-2 font-medium">
							{planName(plan.plan)}
							{#if plan.trialActive}
								<span class="rounded-md bg-muted px-2 py-0.5 text-xs font-semibold"
									>{m.settings_billing_status_trialing()}</span
								>
							{/if}
						</h3>
						<p class="mt-0.5 text-sm text-muted-foreground" data-testid="billing-plan-line">
							{planLine}
						</p>
						{#if periodLine}
							<p class="text-sm text-muted-foreground" data-testid="billing-period">{periodLine}</p>
						{/if}
					</div>
					{#if plan.endsAt && plan.canManage && plan.subscribed}
						<Button
							variant="outline"
							size="sm"
							class="[@media(pointer:coarse)]:min-h-11"
							disabled={working}
							onclick={keep}
							data-testid="billing-keep">{m.postmovo_billing_keep()}</Button
						>
					{/if}
				</div>
				{#if plan.subscribed && plan.canManage}
					<div class="flex flex-wrap items-center gap-4 p-4">
						{@render mark(CreditCard)}
						<div class="min-w-0 flex-1 basis-40">
							<h3 class="font-medium">{m.postmovo_billing_payment_method()}</h3>
							<p class="mt-0.5 text-sm text-muted-foreground">
								{m.postmovo_billing_payment_method_body()}
							</p>
						</div>
						<Button
							variant="outline"
							size="sm"
							class="[@media(pointer:coarse)]:min-h-11"
							disabled={working}
							onclick={updatePaymentMethod}
							data-testid="billing-payment-method">{m.common_update_payment_method()}</Button
						>
					</div>
				{/if}
				{#if plan.trialActive}
					<div class="flex items-center gap-4 p-4">
						{@render mark(ShoppingCart)}
						<div class="min-w-0 flex-1">
							<h3 class="font-medium">{m.postmovo_billing_first_bill()}</h3>
							<p class="mt-0.5 text-sm text-muted-foreground">
								{m.postmovo_billing_first_bill_body()}
							</p>
						</div>
					</div>
				{:else if plan.trialAvailable}
					<div class="flex flex-wrap items-center gap-4 p-4" data-testid="billing-trial-offer">
						{@render mark(Sparkles)}
						<div class="min-w-0 flex-1 basis-56">
							<h3 class="font-medium">{m.postmovo_plan_trial_offer_title({ days: TRIAL_DAYS })}</h3>
							<p class="mt-0.5 text-sm text-muted-foreground">
								{plan.canManage
									? m.postmovo_plan_trial_offer_body()
									: m.postmovo_plan_trial_ask_admin()}
							</p>
						</div>
						{#if plan.canManage}
							<Button
								variant="focal"
								class="[@media(pointer:coarse)]:min-h-11"
								disabled={claiming}
								onclick={startTrial}
								data-testid="billing-trial-start">{m.postmovo_plan_trial_start()}</Button
							>
						{/if}
					</div>
				{/if}
				<div class="flex flex-wrap items-center gap-4 p-4">
					{@render mark(LayoutGrid)}
					<div class="min-w-0 flex-1 basis-40">
						<h3 class="font-medium">{m.postmovo_sidebar_channels()}</h3>
						<p class="mt-0.5 text-sm text-muted-foreground" data-testid="billing-channels">
							{channelsLine}
						</p>
					</div>
					<Button
						variant="outline"
						size="sm"
						class="[@media(pointer:coarse)]:min-h-11"
						href={resolveAppPath('/settings?tab=channels')}
						>{m.postmovo_billing_manage_channels()}</Button
					>
				</div>
				<div class="flex flex-wrap items-center gap-4 p-4">
					{@render mark(Users)}
					<div class="min-w-0 flex-1 basis-40">
						<h3 class="font-medium">{m.settings_instance_users()}</h3>
						<p class="mt-0.5 text-sm text-muted-foreground" data-testid="billing-users">
							{usersLine}
						</p>
					</div>
					<Button
						variant="outline"
						size="sm"
						class="[@media(pointer:coarse)]:min-h-11"
						href={resolveAppPath('/settings?tab=members')}
						>{m.postmovo_billing_manage_team()}</Button
					>
				</div>
			</div>
			{#if failure}
				<InlineNotice tone="error" message={failure} class="mt-3" />
			{/if}
			{#if plan.trialActive}
				<p class="mt-3 text-sm text-muted-foreground">
					{m.postmovo_plan_trial_after({ count: FREE_CHANNEL_LIMIT })}
				</p>
			{/if}
			<p class="mt-4 text-sm text-muted-foreground">
				{m.postmovo_billing_need_help()}
				<a
					class="font-medium text-primary underline underline-offset-4 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					href={SUPPORT_URL}>{m.postmovo_billing_talk_support()}</a
				>
			</p>
		</section>

		{#if plan.canManage && !plan.phoneStore}
			<section class="border-t pt-8" aria-labelledby="billing-email">
				<h2 id="billing-email" class="text-base font-semibold">
					{m.postmovo_billing_email_title()}
				</h2>
				<form class="mt-3 rounded-xl border p-4" onsubmit={saveEmail}>
					<p class="text-sm text-muted-foreground">{m.postmovo_billing_email_body()}</p>
					<Label class="sr-only" for="billing-email-input">{m.postmovo_billing_email_label()}</Label
					>
					<div class="mt-3 flex flex-wrap gap-2">
						<Input
							id="billing-email-input"
							type="email"
							autocomplete="email"
							class="min-w-0 flex-1 basis-60 [@media(pointer:coarse)]:min-h-11"
							placeholder="billing@company.com"
							value={email}
							oninput={(event) => (emailDraft = event.currentTarget.value)}
							data-testid="billing-email-input"
						/>
						<Button
							type="submit"
							variant="focal"
							class="[@media(pointer:coarse)]:min-h-11"
							disabled={!emailDirty || savingEmail}
							data-testid="billing-email-save">{m.common_save()}</Button
						>
					</div>
					{#if emailFailure}
						<InlineNotice tone="error" message={emailFailure} class="mt-3" />
					{/if}
				</form>
			</section>
		{/if}

		{#if plan.canManage && workspace}
			<section class="border-t pt-8" aria-labelledby="billing-invoices">
				<h2 id="billing-invoices" class="text-base font-semibold">
					{m.postmovo_billing_invoices()}
				</h2>
				{#if plan.phoneStore}
					<p class="mt-3 text-sm text-muted-foreground">{plan.phoneStore.receipts()}</p>
				{:else}
					<InvoiceList workspaceId={workspace.id} available={plan.checkoutAvailable} />
				{/if}
			</section>
			<CancelSubscriptionDialog
				bind:open={canceling}
				workspaceId={workspace.id}
				plan={planName(plan.plan)}
				until={longDate(plan.renewsAt)}
			/>
		{/if}
	{/if}
</div>
