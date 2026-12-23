// PostMovo fork: wording shared by the Billing page and the plan dialog.
import { getLocaleTag } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import type { BillingCycle } from './plans.ts';

/** A whole price without its sign: 1280 reads 1,280. */
export function wholePrice(amount: number): string {
	return new Intl.NumberFormat(getLocaleTag()).format(amount);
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

/** "1 channel", "3 channels". */
export function channelCount(count: number): string {
	return count === 1 ? m.postmovo_plan_channel_one() : m.theme_preview_channels({ count });
}

/** "3 channels · billed monthly", or the yearly total when billed yearly. */
export function planBillingLine(channels: number, cycle: BillingCycle, price: number): string {
	if (cycle === 'yearly') {
		const total = wholePrice(price);
		return channels === 1
			? m.postmovo_plan_line_yearly_one({ total })
			: m.postmovo_plan_line_yearly({ count: channels, total });
	}
	return channels === 1
		? m.postmovo_plan_line_monthly_one()
		: m.postmovo_plan_line_monthly({ count: channels });
}

/** Whether the typed billing email differs from the stored one, ignoring outer spaces. */
export function billingEmailChanged(typed: string, stored: string): boolean {
	return typed.trim() !== stored.trim();
}
