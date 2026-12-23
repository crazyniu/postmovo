// PostMovo fork: Buffer's per-channel plans at Buffer's prices. A plan's price
// is per connected channel and falls with volume; yearly billing charges ten months.
export const FREE_CHANNEL_LIMIT = 3;
export const YEARLY_MONTHS = 10;
export const TRIAL_DAYS = 14;

export type PaidPlanID = 'essentials' | 'team';
export type PlanID = 'free' | PaidPlanID;

/** Channels up to `through` (counted from the first) cost `monthly` each per month. */
export interface VolumeRate {
	through: number;
	monthly: number;
}

export interface PaidPlan {
	id: PaidPlanID;
	/** What each of the first channels costs per month, billed monthly. */
	monthlyPerChannel: number;
	rates: readonly VolumeRate[];
}

export const paidPlans: readonly PaidPlan[] = [
	{
		id: 'essentials',
		monthlyPerChannel: 6,
		rates: [
			{ through: 10, monthly: 6 },
			{ through: 25, monthly: 4 },
			{ through: 50, monthly: 3 },
			{ through: Infinity, monthly: 1 }
		]
	},
	{
		id: 'team',
		monthlyPerChannel: 12,
		rates: [
			{ through: 10, monthly: 12 },
			{ through: 25, monthly: 4 },
			{ through: 50, monthly: 3 },
			{ through: Infinity, monthly: 2 }
		]
	}
];

export type BillingCycle = 'monthly' | 'yearly';

/** How many channels cost what, per billing period: 12 Team channels are 10 × $12 and 2 × $4. */
export function rateLines(
	plan: PaidPlan,
	channels: number,
	cycle: BillingCycle
): { channels: number; price: number }[] {
	const count = Math.max(1, Math.floor(channels));
	const lines = [];
	let counted = 0;
	for (const rate of plan.rates) {
		const inTier = Math.min(count, rate.through) - counted;
		if (inTier <= 0) break;
		lines.push({
			channels: inTier,
			price: rate.monthly * (cycle === 'yearly' ? YEARLY_MONTHS : 1)
		});
		counted += inTier;
	}
	return lines;
}

/** What the plan costs for a number of channels, per billing period. */
export function planPrice(plan: PaidPlan, channels: number, cycle: BillingCycle): number {
	return rateLines(plan, channels, cycle).reduce(
		(total, line) => total + line.channels * line.price,
		0
	);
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

/** Whole days left until a trial ends, never below zero. */
export function trialDaysLeft(endsAt: string | undefined, now: Date): number {
	if (!endsAt) return 0;
	const left = new Date(endsAt).getTime() - now.getTime();
	return Math.max(0, Math.ceil(left / 86_400_000));
}
