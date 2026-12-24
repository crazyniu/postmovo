// PostMovo fork: what each plan holds beside the one below it, for the plan
// cards and the order beside the payment form. The numbers typed here are the
// server's: apps/server/internal/services/postmovoplans/limits.go.
import { m } from '#lib/paraglide/messages.js';
import { channelCount, wholeNumber } from './billing.ts';
import { paidPlan, type PaidPlanID } from './plans.ts';

const channels = (id: PaidPlanID) => channelCount(paidPlan(id).channels);
const xPosts = (id: PaidPlanID) =>
	m.postmovo_plan_feature_x_posts({ count: wholeNumber(paidPlan(id).xPosts) });
const storage = (gigabytes: number) => m.postmovo_plan_feature_storage({ size: `${gigabytes} GB` });

export const planFeatures = {
	essentials: [
		() => channels('essentials'),
		m.postmovo_plan_feature_networks,
		m.postmovo_plan_feature_unlimited_posts,
		() => xPosts('essentials'),
		m.postmovo_plan_feature_unlimited_ideas,
		m.postmovo_nav_insights,
		m.postmovo_plan_feature_community,
		() => m.postmovo_plan_feature_api({ count: 3 }),
		() => storage(20),
		m.postmovo_plan_feature_one_user
	],
	team: [
		() => channels('team'),
		m.postmovo_plan_feature_members,
		m.postmovo_plan_feature_access,
		m.postmovo_plan_feature_approval,
		m.postmovo_plan_feature_workspaces,
		() => xPosts('team'),
		() => m.postmovo_plan_feature_more_api({ count: 5 }),
		() => storage(100)
	],
	agency: [
		() => channels('agency'),
		() => xPosts('agency'),
		() => m.postmovo_plan_feature_more_api({ count: 10 }),
		() => storage(500)
	]
} satisfies Record<PaidPlanID, (() => string)[]>;

/** The few that remind the customer, while paying, what the plan brings. */
export function orderFeatures(plan: PaidPlanID): (() => string)[] {
	return planFeatures[plan].slice(1, 5);
}
