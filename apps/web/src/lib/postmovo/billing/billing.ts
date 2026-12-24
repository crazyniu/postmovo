// PostMovo fork: wording shared by the Billing page and the plan dialog.
import { getLocaleTag } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import type { BillingCycle } from './plans.ts';

/** A number as the language writes it: 1280 reads 1,280. */
export function wholeNumber(value: number): string {
	return new Intl.NumberFormat(getLocaleTag()).format(value);
}

/** "January 7, 2027"; nothing for a missing date. */
export function longDate(value: Date | string | undefined): string {
	if (!value) return '';
	return new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'long' }).format(new Date(value));
}

/** An amount with its sign. Every price is in US dollars, so no language needs "US$". */
export function money(amount: number, currency: string): string {
	return moneyFormat(currency).format(amount);
}

/** The same for an amount counted in the currency's smallest unit: 1250 USD is $12.50. */
export function moneyFromSmallestUnit(amount: number, currency: string): string {
	const format = moneyFormat(currency);
	return format.format(amount / 10 ** (format.resolvedOptions().maximumFractionDigits ?? 2));
}

function moneyFormat(currency: string): Intl.NumberFormat {
	return new Intl.NumberFormat(getLocaleTag(), {
		style: 'currency',
		currency,
		currencyDisplay: currency === 'USD' ? 'narrowSymbol' : 'symbol'
	});
}

/** "15 channels". */
export function channelCount(count: number): string {
	return m.theme_preview_channels({ count: wholeNumber(count) });
}

/** "15 channels · billed monthly", or the yearly total when billed yearly. */
export function planBillingLine(channels: number, cycle: BillingCycle, price: number): string {
	const count = wholeNumber(channels);
	return cycle === 'yearly'
		? m.postmovo_plan_line_yearly({ count, total: wholeNumber(price) })
		: m.postmovo_plan_line_monthly({ count });
}

/** Whether the typed billing email differs from the stored one, ignoring outer spaces. */
export function billingEmailChanged(typed: string, stored: string): boolean {
	return typed.trim() !== stored.trim();
}
