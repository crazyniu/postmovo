import { describe, expect, it } from 'vitest';
import sold from '../../../../../server/internal/services/postmovoplans/packages.json';
import {
	TRIAL_DAYS,
	TRIAL_X_POSTS,
	TRIAL_X_REPLIES,
	X_LINK_PACK,
	YEARLY_MONTHS,
	fittingPlan,
	paidPlans,
	planPrice,
	renewalDate,
	trialDaysLeft,
	trialEnd
} from './plans.ts';

describe('the plans on sale', () => {
	it('are the ones the server sells', () => {
		expect(TRIAL_DAYS).toBe(sold.trial_days);
		expect(YEARLY_MONTHS).toBe(sold.yearly_months);
		expect(TRIAL_X_POSTS).toBe(sold.trial_x_posts);
		expect(TRIAL_X_REPLIES).toBe(sold.trial_x_replies);
		expect(X_LINK_PACK).toEqual(sold.x_link_pack);
		expect(
			Object.fromEntries(
				paidPlans.map(({ id, monthly, channels, xPosts, xReplies }) => [
					id,
					{ monthly, channels, x_posts: xPosts, x_replies: xReplies }
				])
			)
		).toEqual(sold.packages);
	});

	it('cost ten months for a year', () => {
		const [essentials] = paidPlans;
		expect(planPrice(essentials!, 'monthly')).toBe(19);
		expect(planPrice(essentials!, 'yearly')).toBe(190);
	});
});

describe('fittingPlan', () => {
	it('is the smallest plan that holds the channels and people', () => {
		expect(fittingPlan(0, 1)).toBe('essentials');
		expect(fittingPlan(5, 1)).toBe('essentials');
		expect(fittingPlan(6, 1)).toBe('team');
		expect(fittingPlan(2, 3)).toBe('team');
		expect(fittingPlan(16, 1)).toBe('agency');
		expect(fittingPlan(101, 1)).toBe('agency');
	});
});

describe('renewalDate', () => {
	const day = (year: number, month: number, date: number) => new Date(year, month - 1, date, 15);

	it('is the same day a month or a year later', () => {
		expect(renewalDate(day(2026, 12, 24), 'monthly')).toEqual(day(2027, 1, 24));
		expect(renewalDate(day(2026, 12, 24), 'yearly')).toEqual(day(2027, 12, 24));
	});

	it('stays inside a shorter month', () => {
		expect(renewalDate(day(2027, 1, 31), 'monthly')).toEqual(day(2027, 2, 28));
		expect(renewalDate(day(2028, 2, 29), 'yearly')).toEqual(day(2029, 2, 28));
	});
});

describe('trialEnd', () => {
	it('is that many days later, also past the end of a year', () => {
		expect(trialEnd(new Date(2026, 11, 24, 15), 14)).toEqual(new Date(2027, 0, 7, 15));
	});
});

describe('trialDaysLeft', () => {
	const now = new Date('2027-01-04T09:00:00Z');

	it('counts a started day as a day left', () => {
		expect(trialDaysLeft('2027-01-18T09:00:00Z', now)).toBe(14);
		expect(trialDaysLeft('2027-01-04T10:00:00Z', now)).toBe(1);
	});

	it('is zero once the trial ended or never started', () => {
		expect(trialDaysLeft('2027-01-04T08:00:00Z', now)).toBe(0);
		expect(trialDaysLeft(undefined, now)).toBe(0);
	});
});
