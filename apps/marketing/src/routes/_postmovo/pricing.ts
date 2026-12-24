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
import { fill } from './i18n/fill';
import englishPricing from './i18n/messages/en/pricing';

export type { BillingCycle, PaidPlanID };
export type PricingMessages = typeof englishPricing;
export type PlanID = 'free' | PaidPlanID;

export const freeChannels = FREE_CHANNEL_LIMIT;
export const yearlyPaidMonths = YEARLY_MONTHS;
export const yearlyFreeMonths = 12 - YEARLY_MONTHS;
export const trialDays = TRIAL_DAYS;
export const maxChannels = 100;
// What the Free plan schedules ahead: posts on each channel, and threads in all.
export const freeScheduledPosts = 10;
export const freeScheduledThreads = 1;
// How many ideas the Free plan keeps, and the API keys each plan gives a person.
export const freeIdeas = 100;
export const apiKeys = { free: 1, essentials: 3, team: 5 } as const;
// API requests in 30 days for each connected channel. Ten channels reach a plan's cap
// (apps/server/internal/services/postmovoplans/usage.go).
const apiRequests = { free: 1000, essentials: 3000, team: 10_000 } as const;
// The one channel the Free plan leaves out.
export const paidChannel = 'x';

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

/** What a paid channel costs a month: Essentials, billed monthly, as the app's plans panel opens. */
export const priceFrom = planMonthly('essentials', 1, 'monthly');

/** The same channel's monthly share when it is billed yearly. Never quote it on its own. */
export const priceYearly = planMonthly('essentials', 1, 'yearly');

export const usd = (amount: number) => `$${amount.toLocaleString('en-US')}`;

/** The price sentence in a language's own words. */
export const localPricingLine = (texts: PricingMessages) =>
	fill(texts.line, { free: freeChannels, price: usd(priceFrom), yearly: usd(priceYearly) });

/** The price sentence in English, for pages that are not translated. */
export const pricingLine = localPricingLine(englishPricing);

/** Per-channel monthly rates by volume, billed monthly: one row per band of channels. */
export const volumeBands = paidPlan('essentials').rates.map((rate, index, rates) => {
	const from = index === 0 ? 1 : (rates[index - 1]?.through ?? 0) + 1;
	return {
		through: rate.through,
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

const planOrder: readonly { id: PlanID; recommended?: boolean }[] = [
	{ id: 'free' },
	{ id: 'essentials', recommended: true },
	{ id: 'team' }
];

/** How many channels are charged at the full rate before the volume discount starts. */
export const fullRateChannels = volumeBands[0]?.through ?? 10;

/** The numbers every pricing text may quote, under the placeholder names translators see. */
export const pricingValues = {
	free: freeChannels,
	price: usd(priceFrom),
	yearly: usd(priceYearly),
	essentials: usd(planMonthly('essentials', 1, 'monthly')),
	team: usd(planMonthly('team', 1, 'monthly')),
	essentialsKeys: apiKeys.essentials,
	teamKeys: apiKeys.team,
	posts: freeScheduledPosts,
	ideas: freeIdeas,
	trial: trialDays,
	months: yearlyFreeMonths,
	paid: yearlyPaidMonths,
	first: fullRateChannels
};

/** The three plan cards in a language's own words. */
export const planCards = (texts: PricingMessages): readonly PlanCard[] =>
	planOrder.map((plan) => {
		const copy = texts.plans[plan.id];
		return {
			...plan,
			name: copy.name,
			tagline: copy.tagline,
			listLabel: copy.listLabel,
			features: copy.features.map((feature) => fill(feature, pricingValues)),
			cta: copy.cta
		};
	});

// `true` is included, `false` is not; a string is the value shown in the cell.
export type PlanValue = boolean | string;

export interface CompareGroup {
	group: string;
	rows: readonly { name: string; values: readonly [PlanValue, PlanValue, PlanValue] }[];
}

type CompareWord = keyof PricingMessages['compare']['values'];
type CompareGroups = PricingMessages['compare']['groups'];
type PlanValues = CompareGroup['rows'][number]['values'];

const all = [true, true, true] as const;
const paid = [false, true, true] as const;
const teamOnly = [false, false, true] as const;

// Which plan gets what: one line for every row the messages name, under the same ids.
const compareCells = (texts: PricingMessages, lang: string) => {
	const amount = new Intl.NumberFormat(lang);
	const word = (key: CompareWord) => fill(texts.compare.values[key], pricingValues);
	return {
		create: {
			ideas: [String(freeIdeas), word('unlimited'), word('unlimited')],
			tags: all,
			templates: all,
			drafts: all
		},
		publish: {
			channels: [word('upTo'), word('perChannel'), word('perChannel')],
			xChannels: paid,
			posts: [String(freeScheduledPosts), word('unlimited'), word('unlimited')],
			threads: [String(freeScheduledThreads), word('unlimited'), word('unlimited')],
			calendar: all,
			queue: all,
			versions: all,
			firstComment: all,
			shortLinks: all,
			groups: paid,
			media: all
		},
		community: { inbox: all, savedReplies: all, score: all },
		insights: { insights: all, reports: all, goal: all },
		collaborate: {
			users: ['1', '1', word('unlimited')],
			access: teamOnly,
			approval: teamOnly,
			workspaces: ['1', '1', word('several')]
		},
		agents: {
			mcp: all,
			api: all,
			apiKeys: [String(apiKeys.free), String(apiKeys.essentials), String(apiKeys.team)],
			apiRequests: [
				amount.format(apiRequests.free),
				amount.format(apiRequests.essentials),
				amount.format(apiRequests.team)
			],
			cli: all,
			webhooks: all
		},
		support: { email: all }
	} satisfies { [G in keyof CompareGroups]: Record<keyof CompareGroups[G]['rows'], PlanValues> };
};

const compareGroup = (
	copy: { name: string; rows: Record<string, string> },
	cells: Record<string, PlanValues>
): CompareGroup => ({
	group: copy.name,
	rows: Object.entries(cells).map(([id, values]) => ({ name: copy.rows[id] ?? id, values }))
});

/** The comparison table in a language's own words, with its numbers written the way `lang` does. */
export const comparison = (texts: PricingMessages, lang: string): readonly CompareGroup[] => {
	const cells = compareCells(texts, lang);
	const groups = texts.compare.groups;
	return [
		compareGroup(groups.create, cells.create),
		compareGroup(groups.publish, cells.publish),
		compareGroup(groups.community, cells.community),
		compareGroup(groups.insights, cells.insights),
		compareGroup(groups.collaborate, cells.collaborate),
		compareGroup(groups.agents, cells.agents),
		compareGroup(groups.support, cells.support)
	];
};
