// PostMovo fork: how long people watched, in the reader's own units.
import { getLocaleTag } from '#lib/i18n.ts';

/** Time watched as its two largest units: 41h 20m, 12m 5s. */
export function formatWatchTime(milliseconds: number, locale = getLocaleTag()): string {
	const seconds = Math.round(milliseconds / 1000);
	const parts = [
		{ unit: 'hour', value: Math.floor(seconds / 3600) },
		{ unit: 'minute', value: Math.floor((seconds % 3600) / 60) },
		{ unit: 'second', value: seconds % 60 }
	];
	const first = parts.findIndex((part) => part.value > 0);
	const shown = first < 0 ? parts.slice(-1) : parts.slice(first, first + 2);
	return shown
		.filter((part, index) => index === 0 || part.value > 0)
		.map(({ unit, value }) =>
			new Intl.NumberFormat(locale, { style: 'unit', unit, unitDisplay: 'narrow' }).format(value)
		)
		.join(' ');
}
