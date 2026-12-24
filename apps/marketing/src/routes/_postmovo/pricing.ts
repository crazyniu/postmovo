// Plans and prices for the marketing pages. Prices and channels come from the app's own plan
// source (apps/web/src/lib/postmovo/billing/plans.ts), and what each plan holds beside them follows
// the server's limits (apps/server/internal/services/postmovoplans/limits.go). Change a plan there
// first, then here.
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

/**
 * Whether customers can buy a plan. Until then every new account is on Free, and the pricing page
 * says so. Turn it on the day payment opens.
 */
export const plansOnSale: boolean = false;

// What each plan holds beside its channels: posts a month on X, gigabytes of media and API keys
// for each person.
const xPosts = { essentials: 100, team: 300, agency: 1000 } satisfies Record<PaidPlanID, number>;
const storage = { essentials: 20, team: 100, agency: 500 } satisfies Record<PaidPlanID, number>;
const apiKeys = { essentials: 3, team: 5, agency: 10 } satisfies Record<PaidPlanID, number>;
// API requests in 30 days once every channel of the plan is connected: each channel adds its share
// up to the plan's cap (apps/server/internal/services/postmovoplans/usage.go).
const apiRequests = {
	essentials: 15_000,
	team: 100_000,
	agency: 300_000
} satisfies Record<PaidPlanID, number>;
// Posts on X during a trial, and the pack that pays for posts with a link there.
const trialXPosts = 10;
const linkPack = { price: 10, posts: 40 };

const paidPlan = (id: PaidPlanID): PaidPlan => {
	const plan = paidPlans.find((candidate) => candidate.id === id);
	if (!plan) throw new Error(`Unknown plan ${id}`);
	return plan;
};
const channels = {
	essentials: paidPlan('essentials').channels,
	team: paidPlan('team').channels,
	agency: paidPlan('agency').channels
} satisfies Record<PaidPlanID, number>;

/** What the plan costs per billing period. */
export const planTotal = (id: PaidPlanID, cycle: BillingCycle) => planPrice(paidPlan(id), cycle);

/** The same cost spread over each month, rounded to a whole dollar. */
export const planMonthly = (id: PaidPlanID, cycle: BillingCycle) =>
	Math.round(planTotal(id, cycle) / (cycle === 'yearly' ? 12 : 1));

/** What the smallest plan costs a month, billed monthly, as the app's plans panel opens. */
export const priceFrom = planTotal('essentials', 'monthly');

export const usd = (amount: number) => `$${amount.toLocaleString('en-US')}`;

/** The numbers any text may quote, under the placeholder names translators see. */
export const pricingValues = {
	price: usd(priceFrom),
	yearly: usd(planTotal('essentials', 'yearly')),
	essentials: usd(planTotal('essentials', 'monthly')),
	team: usd(planTotal('team', 'monthly')),
	agency: usd(planTotal('agency', 'monthly')),
	essentialsChannels: channels.essentials,
	teamChannels: channels.team,
	agencyChannels: channels.agency,
	free: FREE_CHANNEL_LIMIT,
	trial: TRIAL_DAYS,
	months: 12 - YEARLY_MONTHS,
	paid: YEARLY_MONTHS
};

const gigabytes = (lang: string) =>
	new Intl.NumberFormat(lang, { style: 'unit', unit: 'gigabyte' });

/** Those and what each plan holds, for the pricing page, with numbers written the way `lang` does. */
export const planValues = (lang: string) => {
	const number = new Intl.NumberFormat(lang);
	const size = gigabytes(lang);
	return {
		...pricingValues,
		essentialsPosts: number.format(xPosts.essentials),
		teamPosts: number.format(xPosts.team),
		agencyPosts: number.format(xPosts.agency),
		trialPosts: number.format(trialXPosts),
		linkPosts: number.format(linkPack.posts),
		linkPrice: usd(linkPack.price),
		essentialsKeys: apiKeys.essentials,
		teamKeys: apiKeys.team,
		agencyKeys: apiKeys.agency,
		essentialsStorage: size.format(storage.essentials),
		teamStorage: size.format(storage.team),
		agencyStorage: size.format(storage.agency)
	};
};

/** The price sentence in a language's own words. */
export const localPricingLine = (texts: PricingMessages) => fill(texts.line, pricingValues);

/** The price sentence in English, for pages that are not translated. */
export const pricingLine = localPricingLine(englishPricing);

export interface PlanCard {
	id: PaidPlanID;
	name: string;
	channels: number;
	tagline: string;
	// The line above the list: what the plan adds to the one before it.
	listLabel: string;
	features: readonly string[];
	cta: string;
	recommended: boolean;
}

/** The plan cards in a language's own words. */
export const planCards = (texts: PricingMessages, lang: string): readonly PlanCard[] => {
	const values = planValues(lang);
	return paidPlans.map(({ id }) => {
		const copy = texts.plans[id];
		return {
			id,
			name: copy.name,
			channels: channels[id],
			tagline: copy.tagline,
			listLabel: copy.listLabel,
			features: copy.features.map((feature) => fill(feature, values)),
			cta: copy.cta,
			recommended: id === 'team'
		};
	});
};

// `true` is included, `false` is not; a string is the value shown in the cell.
export type PlanValue = boolean | string;

export interface CompareGroup {
	group: string;
	rows: readonly { name: string; values: readonly [PlanValue, PlanValue, PlanValue] }[];
}

type CompareGroups = PricingMessages['compare']['groups'];
type PlanValues = CompareGroup['rows'][number]['values'];

const all = [true, true, true] as const;
const teams = [false, true, true] as const;

// Which plan gets what: one line for every row the messages name, under the same ids.
const compareCells = (texts: PricingMessages, lang: string) => {
	const number = new Intl.NumberFormat(lang);
	const each = (amounts: Record<PaidPlanID, number>, format = number): PlanValues => [
		format.format(amounts.essentials),
		format.format(amounts.team),
		format.format(amounts.agency)
	];
	const { unlimited, several } = texts.compare.values;
	return {
		create: { ideas: all, tags: all, templates: all, drafts: all },
		publish: {
			channels: each(channels),
			networks: all,
			posts: [unlimited, unlimited, unlimited],
			xPosts: each(xPosts),
			calendar: all,
			queue: all,
			versions: all,
			firstComment: all,
			shortLinks: all,
			groups: all,
			media: each(storage, gigabytes(lang))
		},
		community: { inbox: all, savedReplies: all, score: all },
		insights: { insights: all, reports: all, goal: all },
		collaborate: {
			users: ['1', unlimited, unlimited],
			access: teams,
			approval: teams,
			workspaces: ['1', several, several]
		},
		agents: {
			mcp: all,
			api: all,
			apiKeys: each(apiKeys),
			apiRequests: each(apiRequests),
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
