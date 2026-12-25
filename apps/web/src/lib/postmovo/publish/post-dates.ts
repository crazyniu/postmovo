// The Posts page's dates, in the time zone it shows and the person's clock.
import { getLocaleTag } from '#lib/i18n.ts';
import { timeLocale } from '../preferences/personal.svelte.ts';

export interface PostDates {
	/** "Dec 23, 2026". */
	day: (at: string | undefined) => string;
	/** "10:52 PM". */
	time: (at: string | undefined) => string;
	/** That time where room is short: "10 PM" for a full hour on a 12-hour clock. */
	short: (at: string | undefined) => string;
	/** "10:52", for a card that stands beside its hours. */
	bare: (at: string | undefined) => string;
	/** "Dec 23, 10:52 PM GMT+8". */
	moment: (at: string | undefined) => string;
	/** "Dec 23, 2026, 10:52 PM GMT+8". */
	full: (at: string | undefined) => string;
}

/** Without a zone, the browser's. */
export function createPostDates(timeZone: string | undefined): PostDates {
	const day = new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeZone });
	const time = new Intl.DateTimeFormat(timeLocale(), {
		hour: 'numeric',
		minute: '2-digit',
		timeZone
	});
	const hour = new Intl.DateTimeFormat(timeLocale(), { hour: 'numeric', timeZone });
	const short = (at: string | undefined) => {
		if (!at) return '';
		const date = new Date(at);
		const whole =
			time.resolvedOptions().hour12 &&
			time.formatToParts(date).some((part) => part.type === 'minute' && part.value === '00');
		return (whole ? hour : time).format(date);
	};
	const bare = (at: string | undefined) =>
		at
			? time
					.formatToParts(new Date(at))
					.filter((part) => part.type !== 'dayPeriod')
					.map((part) => part.value)
					.join('')
					.trim()
			: '';
	const moment = new Intl.DateTimeFormat(timeLocale(), {
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit',
		timeZone
	});
	const full = new Intl.DateTimeFormat(timeLocale(), {
		dateStyle: 'medium',
		timeStyle: 'short',
		timeZone
	});
	const offset = new Intl.DateTimeFormat('en', { timeZoneName: 'shortOffset', timeZone });
	// Some languages write the zone between the day and the time; it reads better last.
	const zone = (date: Date) =>
		offset.formatToParts(date).find((part) => part.type === 'timeZoneName')?.value ?? '';
	const write = (format: Intl.DateTimeFormat) => (at: string | undefined) =>
		at ? format.format(new Date(at)) : '';
	const withZone = (format: Intl.DateTimeFormat) => (at: string | undefined) =>
		at ? `${format.format(new Date(at))} ${zone(new Date(at))}`.trimEnd() : '';
	return {
		day: write(day),
		time: write(time),
		short,
		bare,
		moment: withZone(moment),
		full: withZone(full)
	};
}
