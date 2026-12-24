// PostMovo fork: what each plan holds beside the one below it, for the plan
// cards and the order beside the payment form. The numbers are the server's:
// apps/server/internal/services/postmovoplans/limits.go.
import { m } from '#lib/paraglide/messages.js';
import { channelCount, wholeNumber } from './billing.ts';
import type { PaidPlanID } from './plans.ts';

const xPosts = (count: number) => m.postmovo_plan_feature_x_posts({ count: wholeNumber(count) });
const storage = (gigabytes: number) => m.postmovo_plan_feature_storage({ size: `${gigabytes} GB` });

export const planFeatures = {
	essentials: [
		() => channelCount(5),
		m.postmovo_plan_feature_networks,
		m.postmovo_plan_feature_unlimited_posts,
		() => xPosts(100),
		m.postmovo_plan_feature_unlimited_ideas,
		m.postmovo_nav_insights,
		m.postmovo_plan_feature_community,
		() => m.postmovo_plan_feature_api({ count: 3 }),
		() => storage(20),
		m.postmovo_plan_feature_one_user
	],
	team: [
		() => channelCount(15),
		m.postmovo_plan_feature_members,
		m.postmovo_plan_feature_access,
		m.postmovo_plan_feature_approval,
		m.postmovo_plan_feature_workspaces,
		() => xPosts(300),
		() => m.postmovo_plan_feature_more_api({ count: 5 }),
		() => storage(100)
	],
	agency: [
		() => channelCount(100),
		() => xPosts(1000),
		() => m.postmovo_plan_feature_more_api({ count: 10 }),
		() => storage(500)
	]
} satisfies Record<PaidPlanID, (() => string)[]>;

/** The few that remind the customer, while paying, what the plan brings. */
export function orderFeatures(plan: PaidPlanID): (() => string)[] {
	return planFeatures[plan].slice(1, 5);
}
