// PostMovo fork: the plans on sale, each at one price for a number of channels.
// Yearly billing charges ten months. The server sells the same ones:
// apps/server/internal/services/postmovoplans/packages.json.
/** Channels of the Free plan, which accounts made before the plans went on sale keep. */
export const FREE_CHANNEL_LIMIT = 3;
export const YEARLY_MONTHS = 10;
export const TRIAL_DAYS = 14;
/** Posts on X during the free trial, and replies that are read there. */
export const TRIAL_X_POSTS = 10;
export const TRIAL_X_REPLIES = 50;
/** X charges more for a post with a link, so those come in packs. The price is in US dollars. */
export const X_LINK_PACK = { price: 10, posts: 40 };

export type PaidPlanID = 'essentials' | 'team' | 'agency';
/**
 * `none`: no plan was picked yet, so nothing is published. `free`: what accounts
 * made before the plans went on sale keep.
 */
export type PlanID = 'none' | 'free' | PaidPlanID;

export interface PaidPlan {
	id: PaidPlanID;
	/** US dollars a month, billed monthly. */
	monthly: number;
	channels: number;
	/** Posts a month on X, and replies that are read there. */
	xPosts: number;
	xReplies: number;
}

export const paidPlans: readonly PaidPlan[] = [
	{ id: 'essentials', monthly: 19, channels: 5, xPosts: 100, xReplies: 100 },
	{ id: 'team', monthly: 39, channels: 15, xPosts: 300, xReplies: 300 },
	{ id: 'agency', monthly: 99, channels: 100, xPosts: 1000, xReplies: 1000 }
];

export function paidPlan(id: PaidPlanID): PaidPlan {
	const plan = paidPlans.find((candidate) => candidate.id === id);
	if (!plan) throw new Error(`Unknown plan ${id}`);
	return plan;
}

export type BillingCycle = 'monthly' | 'yearly';

/** What a plan costs per billing period. */
export function planPrice(plan: PaidPlan, cycle: BillingCycle): number {
	return cycle === 'yearly' ? plan.monthly * YEARLY_MONTHS : plan.monthly;
}

/** Whether the plan brings a team: teammates, approvals and several workspaces. */
export function hasTeam(plan: PlanID): boolean {
	return plan === 'team' || plan === 'agency';
}

/** The smallest plan that holds the channels and people already here. */
export function fittingPlan(channels: number, members: number): PaidPlanID {
	const fitting = paidPlans.find(
		(plan) => plan.channels >= channels && (members <= 1 || hasTeam(plan.id))
	);
	return fitting?.id ?? 'agency';
}

/** The day a plan bought on `from` is paid again: a month or a year on, at most that month's last day. */
export function renewalDate(from: Date, cycle: BillingCycle): Date {
	const next = new Date(from);
	next.setDate(1);
	next.setMonth(next.getMonth() + (cycle === 'yearly' ? 12 : 1));
	const lastDay = new Date(next.getFullYear(), next.getMonth() + 1, 0).getDate();
	next.setDate(Math.min(from.getDate(), lastDay));
	return next;
}

/** The day a trial started on `from` ends and the plan is paid for the first time. */
export function trialEnd(from: Date, days: number): Date {
	const end = new Date(from);
	end.setDate(end.getDate() + days);
	return end;
}

/** Whole days left until a trial ends, never below zero. */
export function trialDaysLeft(endsAt: string | undefined, now: Date): number {
	if (!endsAt) return 0;
	const left = new Date(endsAt).getTime() - now.getTime();
	return Math.max(0, Math.ceil(left / 86_400_000));
}
