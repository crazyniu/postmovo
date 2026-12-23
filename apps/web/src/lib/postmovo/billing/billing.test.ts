import { describe, expect, it } from 'vitest';
import { billingEmailChanged, money, moneyFromSmallestUnit, planBillingLine } from './billing.ts';

describe('planBillingLine', () => {
	it('names the channels and how they are billed', () => {
		expect(planBillingLine(3, 'monthly', 18)).toBe('3 channels · billed monthly');
		expect(planBillingLine(1, 'monthly', 6)).toBe('1 channel · billed monthly');
		expect(planBillingLine(3, 'yearly', 180)).toBe('3 channels · $180 billed yearly');
		expect(planBillingLine(1, 'yearly', 60)).toBe('1 channel · $60 billed yearly');
		expect(planBillingLine(12, 'yearly', 1280)).toBe('12 channels · $1,280 billed yearly');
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
