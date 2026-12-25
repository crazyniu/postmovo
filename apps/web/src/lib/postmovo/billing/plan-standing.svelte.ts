// PostMovo fork: the organization's plan, trial and channel usage, shared by
// the account menu, the channel usage card, the plans panel and every place
// that marks a locked channel.
import { createQuery } from '@tanstack/svelte-query';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { channelCount } from './billing.ts';
import { planDialog } from './plan-dialog-state.svelte.ts';
import {
	TRIAL_DAYS,
	paidPlans,
	trialDaysLeft,
	type BillingCycle,
	type PaidPlan,
	type PlanID
} from './plans.ts';

const planNames = {
	none: m.postmovo_plan_none,
	free: m.postmovo_plan_free,
	essentials: m.postmovo_plan_essentials,
	team: m.settings_plan_team,
	agency: m.postmovo_plan_agency
} satisfies Record<PlanID, () => string>;

export function planName(id: PlanID): string {
	return planNames[id]();
}

function planQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'plan', workspaceId] as const,
		// Paying also happens elsewhere: on Paddle's page, on the phone, in another tab.
		refetchOnWindowFocus: 'always' as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_plan_load_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/plan', {
						params: { path: { id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

/** Shows the plan an action answered with, everywhere at once. */
export function storePlan(workspaceId: string, plan: PlanData): void {
	queryClient.setQueryData(planQueryOptions(workspaceId).queryKey, plan);
	if (plan.plan !== 'none') planDialog.bought('plans');
}

/** The X posts with a link the organization has, as last loaded. */
export function xLinksLeft(workspaceId: string): number {
	const plan = queryClient.getQueryData<PlanData>(planQueryOptions(workspaceId).queryKey);
	return plan?.x_posts?.links_left ?? 0;
}

/** Starts the organization's trial without a card and refreshes everything the plan gates. */
export async function claimTrial(workspaceId: string): Promise<void> {
	const result = await client.POST('/workspaces/{id}/plan/trial', {
		params: { path: { id: workspaceId } }
	});
	if (result.error !== undefined) throw apiProblem(result);
	storePlan(workspaceId, result.data);
}

/** Stores where invoices go; an empty address goes back to the owner's. */
export async function setBillingEmail(workspaceId: string, email: string): Promise<void> {
	const result = await client.PUT('/workspaces/{id}/plan/billing-email', {
		params: { path: { id: workspaceId } },
		body: { email }
	});
	if (result.error !== undefined) throw apiProblem(result);
	storePlan(workspaceId, result.data);
}

export interface PhoneStore {
	/** Says where the plan was bought and who can change it. */
	notice: () => string;
	manage: () => string;
	receipts: () => string;
	/** The store's own list of the person's subscriptions. */
	href: string;
}

const phoneStores = {
	app_store: {
		notice: m.postmovo_billing_app_store_notice,
		manage: m.postmovo_billing_app_store_manage,
		receipts: m.postmovo_billing_app_store_receipts,
		href: 'https://apps.apple.com/account/subscriptions'
	},
	google_play: {
		notice: m.postmovo_billing_google_play_notice,
		manage: m.postmovo_billing_google_play_manage,
		receipts: m.postmovo_billing_google_play_receipts,
		href: 'https://play.google.com/store/account/subscriptions'
	}
} satisfies Record<string, PhoneStore>;

type PlanData = Awaited<ReturnType<ReturnType<typeof planQueryOptions>['queryFn']>>;

/**
 * The channels the plan locks, from the plan already loaded for the shell.
 * For code that picks channels outside a component, such as a new post's
 * default selection.
 */
export function planLockedChannels(workspaceId: string): ReadonlySet<string> {
	const data = queryClient.getQueryData<PlanData>(planQueryOptions(workspaceId).queryKey);
	return new Set(data?.locked_account_ids ?? []);
}

/** Whether another plan lifts a limit of the Free one, and this person can choose it, as last loaded. */
export function canLeaveFreePlan(workspaceId: string): boolean {
	const data = queryClient.getQueryData<PlanData>(planQueryOptions(workspaceId).queryKey);
	return Boolean(data?.enabled && data.can_manage && data.plan === 'free');
}

export function createPlanStanding(workspaceId: () => string) {
	const query = createQuery(() => planQueryOptions(workspaceId()));
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId()),
		enabled: Boolean(workspaceId())
	}));
	const data = $derived(query.data);
	const locked = $derived(new Set(data?.locked_account_ids ?? []));
	const plan = $derived<PlanID>(data?.enabled ? data.plan : 'free');
	const offer = $derived(paidPlans.find((candidate) => candidate.id === plan));
	const channels = $derived(data?.limits.channels);
	const daysLeft = $derived(trialDaysLeft(data?.trial.ends_at, new Date()));
	const statusLine = $derived.by(() => {
		if (!data?.enabled) return '';
		if (data.trial.active) {
			return daysLeft > 1
				? m.postmovo_plan_current_trial({ plan: planName(plan), days: daysLeft })
				: m.postmovo_plan_current_trial_one({ plan: planName(plan) });
		}
		if (plan === 'none') return m.postmovo_plan_needed();
		if (plan === 'free') return m.postmovo_plan_current_free({ count: channels ?? 0 });
		return m.postmovo_plan_current_paid({
			plan: planName(plan),
			channels: channelCount(channels ?? 0)
		});
	});
	return {
		get loaded(): boolean {
			return data !== undefined;
		},
		get failed(): boolean {
			return query.isError && data === undefined;
		},
		/** False on an installation without plans: nothing is limited or sold. */
		get enabled(): boolean {
			return data?.enabled ?? false;
		},
		get plan(): PlanID {
			return plan;
		},
		/** The plan as it is sold; nothing without a plan and on Free. */
		get offer(): PaidPlan | undefined {
			return offer;
		},
		/** One sentence: the plan, or how long its trial still runs. */
		get statusLine(): string {
			return statusLine;
		},
		/** A plan the organization pays for, which a trial is not. */
		get paid(): boolean {
			return offer !== undefined && !data?.trial.active;
		},
		/** What remains once this plan ends and no other is paid for. */
		get planAfter(): 'none' | 'free' {
			return data?.plan_after ?? 'free';
		},
		get trialAvailable(): boolean {
			return data?.trial.available ?? false;
		},
		/** The free trial starts with the first plan that is bought. */
		get trialAtCheckout(): boolean {
			return Boolean(data?.trial.available && data.checkout_available);
		},
		/** Until plans are on sale, the free trial starts without a card. */
		get trialWithoutCard(): boolean {
			return Boolean(data?.trial.available && !data.checkout_available);
		},
		/** A connected channel that had its free trial elsewhere, so that there is none here. */
		get trialUsedChannel(): string | undefined {
			return data?.trial.used_channel;
		},
		get trialActive(): boolean {
			return data?.trial.active ?? false;
		},
		/** A running trial without a card: it ends by itself and nothing is paid. */
		get trialEndsByItself(): boolean {
			return Boolean(data?.trial.active && !data.subscription);
		},
		get trialDays(): number {
			return data?.trial.days ?? TRIAL_DAYS;
		},
		get trialDaysLeft(): number {
			return daysLeft;
		},
		/** How many channels the plan connects; undefined when it has no limit. */
		get channelLimit(): number | undefined {
			return channels;
		},
		get cycle(): BillingCycle {
			return data?.billing_cycle ?? 'monthly';
		},
		get usedChannels(): number | undefined {
			return data?.enabled ? data.connected_channels : accounts.data?.length;
		},
		/** Channels the plan locks: connected, but nothing publishes to them. */
		get locked(): ReadonlySet<string> {
			return locked;
		},
		/** Whether the plan connects X. */
		get xAllowed(): boolean {
			return data?.limits.x ?? true;
		},
		/** Posts on X: how many were made, are left with a link, and can be added. */
		get xPosts(): PlanData['x_posts'] {
			return data?.x_posts;
		},
		get canManage(): boolean {
			return data?.can_manage ?? false;
		},
		get checkoutAvailable(): boolean {
			return data?.checkout_available ?? false;
		},
		/** A subscription bought on the web pays for the plan, so it can be changed and canceled here. */
		get subscribed(): boolean {
			return data?.subscription?.store === 'paddle';
		},
		/** The phone's store that sold the plan. Only that store can change or cancel it. */
		get phoneStore(): PhoneStore | undefined {
			const store = data?.subscription?.store;
			return store === 'app_store' || store === 'google_play' ? phoneStores[store] : undefined;
		},
		get pastDue(): boolean {
			return data?.subscription?.status === 'past_due';
		},
		/** There was a plan, and none came after it: planned posts wait for the next one. */
		get ended(): boolean {
			return plan === 'none' && !data?.trial.available && !data?.trial.used_channel;
		},
		/** A free trial that can be ended early by paying now. */
		get canStart(): boolean {
			return Boolean(
				data?.can_manage &&
				data.trial.active &&
				data.subscription?.store === 'paddle' &&
				!data.subscription.ends_at
			);
		},
		get renewsAt(): string | undefined {
			return data?.subscription?.renews_at;
		},
		/** When a canceled subscription ends; the plan stays until then. */
		get endsAt(): string | undefined {
			return data?.subscription?.ends_at;
		},
		get trialEndsAt(): string | undefined {
			return data?.trial.ends_at;
		},
		/** People with access to a workspace, and how many the plan allows (undefined: no limit). */
		get members(): number {
			return data?.members ?? 0;
		},
		get memberLimit(): number | undefined {
			return data?.limits.users;
		},
		/** Where invoices go. Empty for people who cannot manage the plan. */
		get billingEmail(): string {
			return data?.billing_email ?? '';
		}
	};
}
