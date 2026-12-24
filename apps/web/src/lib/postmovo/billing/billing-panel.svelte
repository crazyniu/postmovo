<script lang="ts">
	// PostMovo fork: Settings › Plans and billing, after Buffer's Billing page:
	// the plan in a card of rows, where invoices go, and the invoices. Changing
	// the plan opens the "Change your plan" dialog instead of another page. The
	// payment method is changed on Paddle's page.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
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
	import { FREE_CHANNEL_LIMIT, planPrice } from './plans.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import NetworkMark from '../network-mark.svelte';
	import {
		billingEmailChanged,
		channelCount,
		longDate,
		money,
		planBillingLine,
		wholeNumber
	} from './billing.ts';
	import CancelSubscriptionDialog from './cancel-subscription-dialog.svelte';
	import ChooseChannelsDialog from './choose-channels-dialog.svelte';
	import { keepPlan, openLink, paymentMethodURL } from './checkout.ts';
	import InvoiceList from './invoice-list.svelte';
	import PhoneStoreNotice from './phone-store-notice.svelte';
	import StartPlanDialog from './start-plan-dialog.svelte';
	import { SUPPORT_URL } from '../support.ts';

	const PRICING_URL = 'https://postmovo.com/pricing';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');

	const trialEnds = $derived(longDate(plan.trialEndsAt));
	const price = $derived(plan.offer ? planPrice(plan.offer, plan.cycle) : 0);
	const periodLine = $derived.by(() => {
		if (plan.endsAt) {
			const date = longDate(plan.endsAt);
			return plan.planAfter === 'free'
				? m.postmovo_billing_ends({ date })
				: m.postmovo_billing_ends_on({ date });
		}
		if (plan.trialActive) return m.postmovo_billing_trial_ends({ date: trialEnds });
		if (plan.renewsAt && !plan.pastDue) {
			return m.postmovo_billing_renews({ date: longDate(plan.renewsAt) });
		}
		return '';
	});
	const planLine = $derived.by(() => {
		if (plan.ended) return m.postmovo_plan_ended();
		if (plan.plan === 'none') return m.postmovo_plan_needed();
		if (plan.plan === 'free') return m.postmovo_billing_free_forever();
		// Only what is paid here has our price: a phone's store has its own.
		const channels = plan.channelLimit ?? 0;
		return plan.subscribed ? planBillingLine(channels, plan.cycle, price) : channelCount(channels);
	});
	const channelsLine = $derived(
		m.postmovo_usage_title({ used: plan.usedChannels ?? 0, limit: plan.channelLimit ?? 0 })
	);
	// The bill that ends the trial, or none.
	const firstBill = $derived.by(() => {
		if (!plan.trialActive || plan.endsAt) return '';
		if (plan.trialEndsByItself) return m.postmovo_billing_first_bill_body();
		return plan.subscribed
			? m.postmovo_billing_first_bill_on({ amount: money(price, 'USD'), date: trialEnds })
			: '';
	});
	const trialOffer = $derived.by(() => {
		if (!plan.canManage) return m.postmovo_plan_trial_ask_admin();
		return plan.trialAtCheckout
			? m.postmovo_plan_trial_checkout({ days: plan.trialDays })
			: m.postmovo_plan_trial_offer_body();
	});
	const changeLabel = $derived(
		plan.plan === 'none' ? m.postmovo_plan_choose() : m.settings_instance_change_plan()
	);
	const usersLine = $derived(
		plan.memberLimit === undefined
			? m.postmovo_billing_users_unlimited({ used: plan.members })
			: m.postmovo_billing_users_count({ used: plan.members, limit: plan.memberLimit })
	);
	const xPostsLine = $derived.by(() => {
		if (!plan.xPosts) return '';
		const count = {
			used: wholeNumber(plan.xPosts.used),
			limit: wholeNumber(plan.xPosts.limit)
		};
		return plan.xPosts.renews_at
			? m.postmovo_x_posts_month({ ...count, date: longDate(plan.xPosts.renews_at) })
			: m.postmovo_x_posts_trial(count);
	});
	const xLinkPack = $derived(plan.canManage ? plan.xPosts?.link_pack : undefined);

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

	let starting = $state(false);
	let canceling = $state(false);
	let choosing = $state(false);
	const cancelable = $derived(plan.subscribed && plan.canManage && !plan.endsAt);
	// Some channels are locked because the plan covers fewer than are connected.
	const crowded = $derived(
		plan.plan !== 'none' && (plan.usedChannels ?? 0) > (plan.channelLimit ?? Infinity)
	);
	// Mails link to the end of a free trial, and to the choice of channels.
	const link = followLinkWorkspace();
	$effect(() => {
		const { searchParams } = page.url;
		const cancel = searchParams.get('cancel') === '1';
		const choose = searchParams.get('channels') === '1';
		if (!(cancel || choose) || !link.arrived || !plan.loaded) return;
		canceling = cancel && cancelable;
		choosing = choose && crowded && plan.canManage;
		void goto(resolveAppPath('/settings?tab=plans'), { replace: true, reset: false });
	});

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

{#snippet mark(Icon?: typeof Layers)}
	<span
		class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
		aria-hidden="true"
		>{#if Icon}<Icon class="size-5" />{:else}<NetworkMark platform="x" class="size-5" />{/if}</span
	>
{/snippet}

<div class="contents" data-testid="billing-panel">
	{#if plan.loaded && !plan.enabled}
		<InlineNotice tone="info" message={m.postmovo_plan_no_limits()} />
	{:else if plan.failed}
		<InlineNotice tone="error" message={m.postmovo_plan_load_failed()} />
	{:else if !plan.loaded}
		<!-- Until the plan arrives, say nothing: a paid workspace must not read "Free". -->
		<Skeleton class="h-64 rounded-xl" />
	{:else}
		<section data-slot="setting-section" aria-labelledby="billing-plan">
			<div class="flex items-center gap-2">
				<h2 id="billing-plan" class="min-w-0 flex-1 font-medium">
					{m.purchase_choice_heading()}
				</h2>
				{#if !plan.phoneStore}
					<Button
						variant="outline"
						class="[@media(pointer:coarse)]:min-h-11"
						onclick={() => planDialog.show()}
						data-testid="billing-change-plan">{changeLabel}</Button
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
						{#if cancelable}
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
				<PhoneStoreNotice store={plan.phoneStore} />
			{/if}
			{#if plan.pastDue}
				<InlineNotice
					tone="error"
					message={m.postmovo_billing_past_due({ plan: planName(plan.plan) })}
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
			<div class="divide-y border bg-card" data-testid="billing-plan-card">
				<div class="flex items-center gap-4 p-3">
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
					<div class="flex flex-wrap items-center gap-4 p-3">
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
				{#if firstBill}
					<div class="flex flex-wrap items-center gap-4 p-3">
						{@render mark(ShoppingCart)}
						<div class="min-w-0 flex-1 basis-40">
							<h3 class="font-medium">{m.postmovo_billing_first_bill()}</h3>
							<p class="mt-0.5 text-sm text-muted-foreground" data-testid="billing-first-bill">
								{firstBill}
							</p>
						</div>
						{#if plan.canStart}
							<Button
								variant="outline"
								size="sm"
								class="[@media(pointer:coarse)]:min-h-11"
								onclick={() => (starting = true)}
								data-testid="billing-start">{m.postmovo_plan_pay_now()}</Button
							>
						{/if}
					</div>
				{:else if plan.trialAvailable}
					<div class="flex flex-wrap items-center gap-4 p-3" data-testid="billing-trial-offer">
						{@render mark(Sparkles)}
						<div class="min-w-0 flex-1 basis-56">
							<h3 class="font-medium">
								{plan.trialAtCheckout
									? m.postmovo_plan_trial_start()
									: m.postmovo_plan_trial_offer_title({
											plan: planName('team'),
											days: plan.trialDays
										})}
							</h3>
							<p class="mt-0.5 text-sm text-muted-foreground">{trialOffer}</p>
						</div>
						{#if plan.canManage}
							<Button
								variant="focal"
								class="[@media(pointer:coarse)]:min-h-11"
								disabled={claiming}
								onclick={plan.trialAtCheckout ? () => planDialog.show() : startTrial}
								data-testid="billing-trial-start"
								>{plan.trialAtCheckout
									? m.postmovo_plan_choose()
									: m.postmovo_plan_trial_start()}</Button
							>
						{/if}
					</div>
				{/if}
				<div class="flex flex-wrap items-center gap-4 p-3">
					{@render mark(LayoutGrid)}
					<div class="min-w-0 flex-1 basis-40">
						<h3 class="font-medium">{m.postmovo_sidebar_channels()}</h3>
						<p class="mt-0.5 text-sm text-muted-foreground" data-testid="billing-channels">
							{channelsLine}
						</p>
						{#if crowded}
							<p class="text-sm text-muted-foreground" data-testid="billing-channels-locked">
								{m.postmovo_billing_channels_locked({ count: wholeNumber(plan.locked.size) })}
							</p>
						{/if}
					</div>
					{#if crowded && plan.canManage}
						<Button
							variant="outline"
							size="sm"
							class="[@media(pointer:coarse)]:min-h-11"
							onclick={() => (choosing = true)}
							data-testid="billing-channels-choose">{m.postmovo_composer_channels_choose()}</Button
						>
					{/if}
					<Button
						variant="outline"
						size="sm"
						class="[@media(pointer:coarse)]:min-h-11"
						href={resolveAppPath('/connections')}>{m.postmovo_billing_manage_channels()}</Button
					>
				</div>
				{#if plan.xPosts}
					<div class="flex flex-wrap items-center gap-4 p-3" data-testid="billing-x-posts">
						{@render mark()}
						<div class="min-w-0 flex-1 basis-40">
							<h3 class="font-medium">{m.postmovo_x_posts()}</h3>
							<p class="mt-0.5 text-sm text-muted-foreground">{xPostsLine}</p>
							<p class="text-sm text-muted-foreground" data-testid="billing-x-replies">
								{m.postmovo_x_replies_read({
									used: wholeNumber(plan.xPosts.replies_read),
									limit: wholeNumber(plan.xPosts.replies_limit)
								})}
							</p>
							{#if plan.xPosts.links_left !== undefined}
								<p class="text-sm text-muted-foreground" data-testid="billing-x-links">
									{m.postmovo_x_links_left({ count: wholeNumber(plan.xPosts.links_left) })}
								</p>
							{/if}
						</div>
						{#if xLinkPack}
							<Button
								variant="outline"
								size="sm"
								class="[@media(pointer:coarse)]:min-h-11"
								onclick={() => planDialog.show('x-links')}
								data-testid="billing-x-links-add"
								>{m.postmovo_x_links_add({ count: wholeNumber(xLinkPack.posts) })}</Button
							>
						{/if}
					</div>
				{/if}
				<div class="flex flex-wrap items-center gap-4 p-3">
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
						href={resolveAppPath('/members')}>{m.postmovo_billing_manage_team()}</Button
					>
				</div>
			</div>
			{#if failure}
				<InlineNotice tone="error" message={failure} />
			{/if}
			{#if plan.trialEndsByItself}
				<p class="text-sm text-muted-foreground">
					{m.postmovo_plan_trial_after({ count: FREE_CHANNEL_LIMIT })}
				</p>
			{/if}
			<p class="text-sm text-muted-foreground">
				{m.postmovo_billing_need_help()}
				<a
					class="font-medium text-primary underline underline-offset-4 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					href={SUPPORT_URL}>{m.postmovo_billing_talk_support()}</a
				>
			</p>
		</section>

		{#if plan.canManage && !plan.phoneStore}
			<section data-slot="setting-section" aria-labelledby="billing-email">
				<h2 id="billing-email" class="font-medium">
					{m.postmovo_billing_email_title()}
				</h2>
				<form class="border bg-card p-3" onsubmit={saveEmail}>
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
			<section data-slot="setting-section" aria-labelledby="billing-invoices">
				<h2 id="billing-invoices" class="font-medium">
					{m.postmovo_billing_invoices()}
				</h2>
				{#if plan.phoneStore}
					<p class="text-sm text-muted-foreground">{plan.phoneStore.receipts()}</p>
				{:else}
					<InvoiceList workspaceId={workspace.id} available={plan.checkoutAvailable} />
				{/if}
			</section>
			<StartPlanDialog bind:open={starting} workspaceId={workspace.id} />
			<ChooseChannelsDialog bind:open={choosing} workspaceId={workspace.id} />
			<CancelSubscriptionDialog
				bind:open={canceling}
				workspaceId={workspace.id}
				plan={planName(plan.plan)}
				until={longDate(plan.renewsAt)}
				after={plan.planAfter}
			/>
		{/if}
	{/if}
</div>
