import { describe, expect, it } from 'vitest';
import { FREE_CHANNEL_LIMIT, paidPlans, planPrice, planStanding } from './plans.ts';

const essentials = paidPlans.find((plan) => plan.id === 'essentials')!;

describe('planPrice', () => {
	it('charges per channel, and ten months for a year', () => {
		expect(planPrice(essentials, 5, 'monthly')).toBe(25);
		expect(planPrice(essentials, 5, 'yearly')).toBe(250);
	});

	it('never prices fewer than one channel', () => {
		expect(planPrice(essentials, 0, 'monthly')).toBe(5);
	});
});

describe('planStanding', () => {
	it('treats no subscription as the free plan', () => {
		expect(planStanding(undefined)).toEqual({
			name: undefined,
			channelLimit: FREE_CHANNEL_LIMIT,
			paid: false
		});
	});

	it('uses an active subscription and its channel limit', () => {
		expect(
			planStanding({ plan_id: 'team', status: 'active', limits: { social_accounts: 12 } })
		).toEqual({ name: 'Team', channelLimit: 12, paid: true });
	});

	it('falls back to free once a subscription is canceled', () => {
		expect(planStanding({ plan_id: 'team', status: 'canceled' }).paid).toBe(false);
	});
});
