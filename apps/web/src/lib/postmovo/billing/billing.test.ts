import { describe, expect, it } from 'vitest';
import {
	billingEmailChanged,
	longDate,
	money,
	moneyFromSmallestUnit,
	planBillingLine
} from './billing.ts';

describe('planBillingLine', () => {
	it('names the channels and how they are billed', () => {
		expect(planBillingLine(15, 'monthly', 39)).toBe('15 channels · billed monthly');
		expect(planBillingLine(15, 'yearly', 390)).toBe('15 channels · $390 billed yearly');
		expect(planBillingLine(1000, 'yearly', 1280)).toBe('1,000 channels · $1,280 billed yearly');
	});
});

describe('longDate', () => {
	it('writes the month out and leaves a missing date empty', () => {
		expect(longDate(new Date(2027, 0, 7, 15))).toBe('January 7, 2027');
		expect(longDate(undefined)).toBe('');
	});
});

describe('money', () => {
	it('counts whole units, or the smallest unit of the currency', () => {
		expect(money(67.2, 'USD')).toBe('$67.20');
		expect(moneyFromSmallestUnit(6720, 'USD')).toBe('$67.20');
		expect(moneyFromSmallestUnit(6720, 'JPY')).toBe('¥6,720');
	});
});

describe('billingEmailChanged', () => {
	it('ignores spaces around the address', () => {
		expect(billingEmailChanged(' owner@example.com ', 'owner@example.com')).toBe(false);
		expect(billingEmailChanged('billing@example.com', 'owner@example.com')).toBe(true);
		expect(billingEmailChanged('', 'owner@example.com')).toBe(true);
	});
});
