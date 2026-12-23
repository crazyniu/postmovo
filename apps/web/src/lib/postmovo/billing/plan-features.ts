// PostMovo fork: what each plan adds to the one below it, for the plan cards
// and the order beside the payment form.
import { m } from '#lib/paraglide/messages.js';
import type { PaidPlanID, PlanID } from './plans.ts';

export const planFeatures = {
	free: [
		m.postmovo_plan_feature_free_channels,
		m.postmovo_plan_feature_scheduling,
		m.postmovo_plan_feature_free_posts,
		m.postmovo_plan_feature_free_thread,
		m.postmovo_plan_feature_free_ideas,
		m.postmovo_plan_feature_free_user,
		m.postmovo_plan_feature_free_api,
		m.postmovo_nav_insights,
		m.postmovo_plan_feature_community
	],
	essentials: [
		m.postmovo_plan_feature_any_channels,
		m.postmovo_plan_feature_x,
		m.postmovo_plan_feature_unlimited_posts,
		m.postmovo_plan_feature_unlimited_ideas,
		m.postmovo_groups_title,
		m.postmovo_plan_feature_essentials_api
	],
	team: [
		m.postmovo_plan_feature_members,
		m.postmovo_plan_feature_access,
		m.postmovo_plan_feature_approval,
		m.postmovo_plan_feature_workspaces,
		m.postmovo_plan_feature_team_api
	]
} satisfies Record<PlanID, (() => string)[]>;

/** The few that remind the customer, while paying, what the plan brings. */
export const orderFeatures = {
	essentials: planFeatures.essentials.slice(1, 5),
	team: planFeatures.team.slice(0, 4)
} satisfies Record<PaidPlanID, (() => string)[]>;
