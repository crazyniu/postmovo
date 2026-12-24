// How the calendar writes its days and hours, in the app's language.
import { getLocaleTag } from '#lib/i18n.ts';
import { timeLocale } from '../preferences/personal.svelte.ts';

const noon = (day: string) => new Date(`${day}T12:00:00Z`);

export function createCalendarDays() {
	const format = (options: Intl.DateTimeFormatOptions, locale = getLocaleTag()) =>
		new Intl.DateTimeFormat(locale, { ...options, timeZone: 'UTC' });
	const weekday = format({ weekday: 'short' });
	const long = format({ weekday: 'long', month: 'long', day: 'numeric' });
	const first = format({ month: 'short', day: 'numeric' });
	const month = format({ month: 'long', year: 'numeric' });
	const range = format({ month: 'short', day: 'numeric', year: 'numeric' });
	const hour = format({ hour: 'numeric', minute: '2-digit' }, timeLocale());
	const day = (value: string) => String(Number(value.slice(8)));
	return {
		/** "Thu". */
		weekday: (value: string) => weekday.format(noon(value)),
		/** "Thursday, December 24". */
		long: (value: string) => long.format(noon(value)),
		/** "24". */
		day,
		/** "24", and "Dec 1" where a month starts. */
		number: (value: string) => (value.endsWith('-01') ? first.format(noon(value)) : day(value)),
		/** "December 2026". */
		month: (value: string) => month.format(noon(value)),
		/** "Dec 20 – 26, 2026". */
		range: (from: string, to: string) => range.formatRange(noon(from), noon(to)),
		/** "6:00 AM". */
		hour: (value: number) => hour.format(Date.UTC(2026, 0, 1, value))
	};
}
export type CalendarDays = ReturnType<typeof createCalendarDays>;
