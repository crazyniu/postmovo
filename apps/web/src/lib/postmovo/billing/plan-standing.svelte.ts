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
import { FREE_CHANNEL_LIMIT, trialDaysLeft, type BillingCycle, type PlanID } from './plans.ts';

const planNames = {
	free: m.postmovo_plan_free,
	essentials: m.postmovo_plan_essentials,
	team: m.settings_plan_team
} satisfies Record<PlanID, () => string>;

export function planName(id: PlanID): string {
	return planNames[id]();
}

function planQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'plan', workspaceId] as const,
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
}

/** Starts the organization's 14-day trial and refreshes everything the plan gates. */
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

/** The same for whether this server sells plans; true until its answer is there. */
export function plansOffered(workspaceId: string): boolean {
	const data = queryClient.getQueryData<PlanData>(planQueryOptions(workspaceId).queryKey);
	return data?.enabled !== false;
}

export function createPlanStanding(workspaceId: () => string) {
	const query = createQuery(() => planQueryOptions(workspaceId()));
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId()),
		enabled: Boolean(workspaceId())
	}));
	const data = $derived(query.data);
	const locked = $derived(new Set(data?.locked_account_ids ?? []));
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
			return data?.enabled ? data.plan : 'free';
		},
		/** A plan the organization pays for, which a trial is not. */
		get paid(): boolean {
			return Boolean(data?.enabled) && data?.plan !== 'free' && !data?.trial.active;
		},
		get trialAvailable(): boolean {
			return data?.trial.available ?? false;
		},
		get trialActive(): boolean {
			return data?.trial.active ?? false;
		},
		get trialDaysLeft(): number {
			return trialDaysLeft(data?.trial.ends_at, new Date());
		},
		/** How many channels the plan connects; undefined when it has no limit. */
		get channelLimit(): number | undefined {
			if (!data) return FREE_CHANNEL_LIMIT;
			return data.limits.channels;
		},
		get paidChannels(): number {
			return data?.paid_channels ?? 0;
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
		/** People in the organization, and how many the plan allows (undefined: no limit). */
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
