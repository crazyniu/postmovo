// PostMovo fork: how long people watched, in the reader's own units.
import { getLocaleTag } from '#lib/i18n.ts';

/** Time watched in its largest unit, hours to a tenth below a hundred: 150h, 2.3h, 12m. */
export function formatWatchTime(milliseconds: number, locale = getLocaleTag()): string {
	const seconds = Math.round(milliseconds / 1000);
	const hours = seconds / 3600;
	const inUnit = (unit: string, value: number, maximumFractionDigits = 0) =>
		new Intl.NumberFormat(locale, {
			style: 'unit',
			unit,
			unitDisplay: 'narrow',
			maximumFractionDigits
		}).format(value);
	if (hours >= 1) return inUnit('hour', hours, hours < 100 ? 1 : 0);
	return seconds >= 60 ? inUnit('minute', Math.floor(seconds / 60)) : inUnit('second', seconds);
}
