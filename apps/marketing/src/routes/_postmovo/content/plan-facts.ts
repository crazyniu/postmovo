// What PostMovo costs, for articles. A text writes `{{essentials}}` for the price and `{{trial}}`
// for the free days, and the build puts in what the plans say that day, so a changed price or trial
// needs no edit of a hundred files. Sums in comparison tables are typed: go over them by hand.
import { planTotal, pricingValues, usd } from '../pricing';

type PaidPlan = Parameters<typeof planTotal>[0];

// With yearly billing, spread over its months to the cent: that is how other tools state theirs.
const aMonth = (id: PaidPlan) => {
	const amount = planTotal(id, 'yearly') / 12;
	return Number.isInteger(amount) ? usd(amount) : `$${amount.toFixed(2)}`;
};

const facts = new Map([
	['trial', String(pricingValues.trial)],
	['essentials', pricingValues.essentials],
	['team', pricingValues.team],
	['agency', pricingValues.agency],
	['essentials-yearly', aMonth('essentials')],
	['team-yearly', aMonth('team')],
	['agency-yearly', aMonth('agency')]
]);

export const planFacts = (markdown: string, source: string) =>
	markdown.replace(/\{\{([a-z-]+)\}\}/gu, (_match, name: string) => {
		const fact = facts.get(name);
		if (fact === undefined) throw new Error(`${source}: no plan fact is called "${name}"`);
		return fact;
	});
