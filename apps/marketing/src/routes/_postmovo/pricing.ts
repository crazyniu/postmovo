// Plans and prices for the marketing pages. The numbers come from the app's own plan source
// (apps/web/src/lib/postmovo/billing/plans.ts) and the split of features between plans follows
// its plans panel (plans-panel.svelte). Change a plan there first, then here.
import {
	FREE_CHANNEL_LIMIT,
	TRIAL_DAYS,
	YEARLY_MONTHS,
	paidPlans,
	planPrice,
	type BillingCycle,
	type PaidPlan,
	type PaidPlanID
} from '#lib/postmovo/billing/plans.ts';

export type { BillingCycle, PaidPlanID };
export type PlanID = 'free' | PaidPlanID;

export const freeChannels = FREE_CHANNEL_LIMIT;
export const yearlyFreeMonths = 12 - YEARLY_MONTHS;
export const trialDays = TRIAL_DAYS;
export const maxChannels = 100;

const paidPlan = (id: PaidPlanID): PaidPlan => {
	const plan = paidPlans.find((candidate) => candidate.id === id);
	if (!plan) throw new Error(`Unknown plan ${id}`);
	return plan;
};

/** What the plan costs per billing period for a number of channels. */
export const planTotal = (id: PaidPlanID, channels: number, cycle: BillingCycle) =>
	planPrice(paidPlan(id), channels, cycle);

/** The same cost spread over each month, rounded to a whole dollar. */
export const planMonthly = (id: PaidPlanID, channels: number, cycle: BillingCycle) =>
	Math.round(planTotal(id, channels, cycle) / (cycle === 'yearly' ? 12 : 1));

/** The lowest price of a paid channel per month: Essentials, billed yearly. */
export const priceFrom = planMonthly('essentials', 1, 'yearly');

export const pricingLine = `PostMovo is free for up to ${freeChannels} channels. Paid plans start at $${priceFrom} per channel a month, billed yearly.`;

export const usd = (amount: number) => `$${amount.toLocaleString('en-US')}`;

/** Per-channel monthly rates by volume, billed monthly: one row per band of channels. */
export const volumeBands = paidPlan('essentials').rates.map((rate, index, rates) => {
	const from = index === 0 ? 1 : (rates[index - 1]?.through ?? 0) + 1;
	return {
		label: Number.isFinite(rate.through) ? `${from}–${rate.through}` : `${from}+`,
		essentials: rate.monthly,
		team: paidPlan('team').rates[index]?.monthly ?? rate.monthly
	};
});

export interface PlanCard {
	id: PlanID;
	name: string;
	tagline: string;
	// The line above the list: what the plan adds to the one before it.
	listLabel: string;
	features: readonly string[];
	cta: string;
	recommended?: boolean;
}

export const planCards: readonly PlanCard[] = [
	{
		id: 'free',
		name: 'Free',
		tagline: 'For getting started and trying every channel you care about.',
		listLabel: 'Included:',
		features: [
			`Up to ${freeChannels} channels, X not included`,
			'Calendar and queue scheduling',
			'10 scheduled posts per channel',
			'1 scheduled thread',
			'Ideas board, tags and templates',
			'Community inbox',
			'Insights',
			'AI agents over MCP',
			'REST API, CLI and SDK',
			'1 user'
		],
		cta: 'Get started for free'
	},
	{
		id: 'essentials',
		name: 'Essentials',
		tagline: 'For creators and businesses that publish to more channels.',
		listLabel: 'Everything in Free, plus:',
		features: [
			'As many channels as you pay for',
			'X channels',
			'Unlimited scheduled posts and threads',
			'1 user'
		],
		cta: 'Get started',
		recommended: true
	},
	{
		id: 'team',
		name: 'Team',
		tagline: 'For teams and agencies that plan, review and publish together.',
		listLabel: 'Everything in Essentials, plus:',
		features: ['Unlimited team members', 'Access levels', 'Content approval', 'Several workspaces'],
		cta: 'Get started'
	}
];

// `true` is included, `false` is not; a string is the value shown in the cell.
export type PlanValue = boolean | string;

export interface CompareGroup {
	group: string;
	rows: readonly { name: string; values: readonly [PlanValue, PlanValue, PlanValue] }[];
}

const all = [true, true, true] as const;
const paid = [false, true, true] as const;
const teamOnly = [false, false, true] as const;
const paidChannels = 'Pay per channel';

export const comparison: readonly CompareGroup[] = [
	{
		group: 'Create',
		rows: [
			{ name: 'Ideas board', values: all },
			{ name: 'Tags', values: all },
			{ name: 'Post templates', values: all },
			{ name: 'Drafts', values: all }
		]
	},
	{
		group: 'Publish',
		rows: [
			{ name: 'Channels', values: [`Up to ${freeChannels}`, paidChannels, paidChannels] },
			{ name: 'X channels', values: paid },
			{ name: 'Scheduled posts per channel', values: ['10', 'Unlimited', 'Unlimited'] },
			{ name: 'Scheduled threads', values: ['1', 'Unlimited', 'Unlimited'] },
			{ name: 'Calendar with drag and drop', values: all },
			{ name: 'A queue and posting times for each channel', values: all },
			{ name: 'A version of each post for each channel', values: all },
			{ name: 'First comment scheduling', values: all },
			{ name: 'Short links with click tracking', values: all },
			{ name: 'Channel groups', values: all },
			{ name: 'Media library', values: all }
		]
	},
	{
		group: 'Community',
		rows: [
			{ name: 'Reply to comments in one inbox', values: all },
			{ name: 'Saved replies', values: all },
			{ name: 'Comment score', values: all }
		]
	},
	{
		group: 'Insights',
		rows: [
			{ name: 'Channel and post insights', values: all },
			{ name: 'PDF and Markdown reports', values: all },
			{ name: 'Posting goal and streak', values: all }
		]
	},
	{
		group: 'Collaborate',
		rows: [
			{ name: 'Users', values: ['1', '1', 'Unlimited'] },
			{ name: 'Access levels', values: teamOnly },
			{ name: 'Content approval', values: teamOnly },
			{ name: 'Workspaces', values: ['1', '1', 'Several'] }
		]
	},
	{
		group: 'AI agents and developers',
		rows: [
			{ name: 'MCP server for Claude, ChatGPT, Cursor and more', values: all },
			{ name: 'REST API and TypeScript SDK', values: all },
			{ name: 'CLI and n8n node', values: all },
			{ name: 'Webhooks', values: all }
		]
	},
	{
		group: 'Support',
		rows: [{ name: 'Email support', values: all }]
	}
];
