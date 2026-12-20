// PostMovo fork: Buffer's per-channel plans, as the PRD prices them. A plan's
// price is per connected channel; yearly billing charges ten months.
import { hostedPlanDefinition } from '@openpost/plan-catalog';

export const FREE_CHANNEL_LIMIT = 3;
export const YEARLY_MONTHS = 10;

export type PaidPlanID = 'essentials' | 'team';

export interface PaidPlan {
	id: PaidPlanID;
	monthlyPerChannel: number;
}

export const paidPlans: readonly PaidPlan[] = [
	{ id: 'essentials', monthlyPerChannel: 5 },
	{ id: 'team', monthlyPerChannel: 10 }
];

export type BillingCycle = 'monthly' | 'yearly';

/** What the plan costs for a number of channels, per billing period. */
export function planPrice(plan: PaidPlan, channels: number, cycle: BillingCycle): number {
	const count = Math.max(1, Math.floor(channels));
	return plan.monthlyPerChannel * count * (cycle === 'yearly' ? YEARLY_MONTHS : 1);
}

export interface PlanStanding {
	/** The plan's display name, or undefined for the free plan. */
	name: string | undefined;
	channelLimit: number;
	paid: boolean;
}

interface BillingSnapshot {
	plan_id?: string;
	status?: string;
	limits?: Record<string, number> | null;
}

const activeStatuses = new Set(['active', 'trialing', 'past_due']);

/** The organization's plan from its billing snapshot; no subscription is Free. */
export function planStanding(status: BillingSnapshot | undefined): PlanStanding {
	const definition = status?.plan_id ? hostedPlanDefinition(status.plan_id) : undefined;
	if (!definition || !activeStatuses.has(status?.status ?? '')) {
		return { name: undefined, channelLimit: FREE_CHANNEL_LIMIT, paid: false };
	}
	return {
		name: definition.name,
		channelLimit: status?.limits?.social_accounts ?? definition.limits.social_accounts,
		paid: true
	};
}

/** Hosted billing exists only on the cloud edition, which the server marks in the page. */
export function hostedBillingAvailable(): boolean {
	return (
		typeof document !== 'undefined' &&
		document.querySelector('meta[name="openpost-edition"]')?.getAttribute('content') === 'cloud'
	);
}
