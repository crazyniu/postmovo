import { describe, expect, it } from 'vitest';
import soldRates from '../../../../../server/internal/services/postmovobilling/rates.json';
import { YEARLY_MONTHS, paidPlans, planPrice, renewalDate, trialDaysLeft } from './plans.ts';

const essentials = paidPlans.find((plan) => plan.id === 'essentials')!;
const team = paidPlans.find((plan) => plan.id === 'team')!;

describe('planPrice', () => {
	it('charges per channel, and ten months for a year', () => {
		expect(planPrice(essentials, 5, 'monthly')).toBe(30);
		expect(planPrice(essentials, 5, 'yearly')).toBe(300);
		expect(planPrice(team, 1, 'yearly')).toBe(120);
	});

	it('charges less for each channel past ten, twenty-five and fifty', () => {
		expect(planPrice(essentials, 10, 'monthly')).toBe(60);
		expect(planPrice(essentials, 11, 'monthly')).toBe(64);
		expect(planPrice(essentials, 25, 'monthly')).toBe(120);
		expect(planPrice(essentials, 50, 'monthly')).toBe(195);
		expect(planPrice(essentials, 51, 'monthly')).toBe(196);
		expect(planPrice(team, 25, 'monthly')).toBe(180);
		expect(planPrice(team, 50, 'monthly')).toBe(255);
		expect(planPrice(team, 52, 'monthly')).toBe(259);
	});

	it('shows the rates the server sells', () => {
		expect(soldRates.yearly_months).toBe(YEARLY_MONTHS);
		for (const plan of paidPlans) {
			const sold = soldRates.plans[plan.id];
			expect(plan.rates.map((rate) => rate.monthly)).toEqual(sold.map((rate) => rate.monthly));
			// The last rate has no end here; the server stops at a thousand channels.
			expect(plan.rates.slice(0, -1).map((rate) => rate.through)).toEqual(
				sold.slice(0, -1).map((rate) => rate.through)
			);
		}
	});

	it('never prices fewer than one channel', () => {
		expect(planPrice(essentials, 0, 'monthly')).toBe(6);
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
