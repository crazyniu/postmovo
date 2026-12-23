import { CalendarDate, fromDate } from '@internationalized/date';

export interface ParsedScheduleInput {
	date: CalendarDate;
	time: string;
}

const WEEKDAY_INDEXES = new Map<string, number>([
	['sunday', 0],
	['sun', 0],
	['monday', 1],
	['mon', 1],
	['tuesday', 2],
	['tue', 2],
	['tues', 2],
	['wednesday', 3],
	['wed', 3],
	['thursday', 4],
	['thu', 4],
	['thurs', 4],
	['friday', 5],
	['fri', 5],
	['saturday', 6],
	['sat', 6]
]);

const MONTH_INDEXES = new Map<string, number>([
	['january', 0],
	['jan', 0],
	['february', 1],
	['feb', 1],
	['march', 2],
	['mar', 2],
	['april', 3],
	['apr', 3],
	['may', 4],
	['june', 5],
	['jun', 5],
	['july', 6],
	['jul', 6],
	['august', 7],
	['aug', 7],
	['september', 8],
	['sep', 8],
	['sept', 8],
	['october', 9],
	['oct', 9],
	['november', 10],
	['nov', 10],
	['december', 11],
	['dec', 11]
]);

function toCalendarDate(date: Date, useUTC = false): CalendarDate {
	return new CalendarDate(
		useUTC ? date.getUTCFullYear() : date.getFullYear(),
		(useUTC ? date.getUTCMonth() : date.getMonth()) + 1,
		useUTC ? date.getUTCDate() : date.getDate()
	);
}

function toTime(date: Date, useUTC = false): string {
	const hours = useUTC ? date.getUTCHours() : date.getHours();
	const minutes = useUTC ? date.getUTCMinutes() : date.getMinutes();
	return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}`;
}

function parsed(date: Date, useUTC = false): ParsedScheduleInput {
	return {
		date: toCalendarDate(date, useUTC),
		time: toTime(date, useUTC)
	};
}

function workspaceWallClock(instant: Date, timeZone: string): Date {
	let zoned: ReturnType<typeof fromDate>;
	try {
		zoned = fromDate(instant, timeZone);
	} catch {
		zoned = fromDate(instant, 'UTC');
	}
	return new Date(
		Date.UTC(
			zoned.year,
			zoned.month - 1,
			zoned.day,
			zoned.hour,
			zoned.minute,
			zoned.second,
			zoned.millisecond
		)
	);
}

function parsedInstant(instant: Date, timeZone: string): ParsedScheduleInput {
	const zoned = fromDate(instant, timeZone);
	return {
		date: new CalendarDate(zoned.year, zoned.month, zoned.day),
		time: `${zoned.hour.toString().padStart(2, '0')}:${zoned.minute.toString().padStart(2, '0')}`
	};
}

// Every word the rules below understand. Any other word means the phrase was not understood.
const KNOWN_WORDS =
	/^(?:in|at|on|the|t|next|this|week|today|tomorrow|tonight|morning|afternoon|evening|noon|midnight|am|pm|oclock)$/;

function understands(input: string): boolean {
	return (input.match(/\p{L}+/gu) ?? []).every(
		(word) => KNOWN_WORDS.test(word) || WEEKDAY_INDEXES.has(word) || MONTH_INDEXES.has(word)
	);
}

/** The hour meant by "friday evening" when no clock time follows. */
function defaultHour(input: string): number {
	if (/\b(?:tonight|evening)\b/.test(input)) return 20;
	return /\bafternoon\b/.test(input) ? 15 : 9;
}

function parseTime(input: string): { hour: number; minute: number } | null {
	if (/\bnoon\b/.test(input)) return { hour: 12, minute: 0 };
	if (/\bmidnight\b/.test(input)) return { hour: 0, minute: 0 };

	const matches = Array.from(input.matchAll(/\b(at\s*)?(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\b/g));
	const explicitMatches = matches.filter((match) => !!match[1] || !!match[3] || !!match[4]);
	const match =
		explicitMatches.length > 0
			? explicitMatches[explicitMatches.length - 1]
			: matches[matches.length - 1];
	if (!match) return null;

	let hour = Number.parseInt(match[2], 10);
	const minute = match[3] ? Number.parseInt(match[3], 10) : 0;
	const evening = /\b(?:evening|tonight)\b/.test(input);
	// "Tonight at 12" or "at 1" is not noon or 13:00: ask again.
	if (evening && !match[4] && ((hour > 0 && hour < 5) || hour === 12)) return null;
	const laterHalf = (evening || /\bafternoon\b/.test(input)) && hour > 0 && hour < 12;
	const meridiem = match[4] ?? (laterHalf ? 'pm' : undefined);

	if (!Number.isFinite(hour) || !Number.isFinite(minute) || minute < 0 || minute > 59) {
		return null;
	}
	if (meridiem && (hour < 1 || hour > 12)) return null;
	if (meridiem === 'am') {
		if (hour === 12) hour = 0;
	} else if (meridiem === 'pm') {
		if (hour < 12) hour += 12;
	}
	if (hour < 0 || hour > 23) return null;
	return { hour, minute };
}

function applyTime(
	date: Date,
	time: { hour: number; minute: number } | null,
	fallbackHour = 9,
	useUTC = false
) {
	const next = new Date(date);
	if (useUTC) next.setUTCHours(time?.hour ?? fallbackHour, time?.minute ?? 0, 0, 0);
	else next.setHours(time?.hour ?? fallbackHour, time?.minute ?? 0, 0, 0);
	return next;
}

function nextWeekday(
	base: Date,
	targetDay: number,
	forceNext: boolean,
	timeInput: string,
	useUTC = false
): Date {
	const time = parseTime(timeInput);
	const fallbackHour = defaultHour(timeInput);
	let daysUntil = (targetDay - (useUTC ? base.getUTCDay() : base.getDay()) + 7) % 7;
	if (forceNext || daysUntil === 0) {
		const candidate = applyTime(base, time, fallbackHour, useUTC);
		if (forceNext || candidate.getTime() <= base.getTime())
			daysUntil = daysUntil === 0 ? 7 : daysUntil;
	}
	const next = new Date(base);
	if (useUTC) next.setUTCDate(base.getUTCDate() + daysUntil);
	else next.setDate(base.getDate() + daysUntil);
	return applyTime(next, time, fallbackHour, useUTC);
}

/** "next week friday": that day of the coming Monday-to-Sunday week. */
function weekdayOfNextWeek(
	base: Date,
	targetDay: number,
	timeInput: string,
	useUTC: boolean
): Date {
	const next = new Date(base);
	const today = useUTC ? base.getUTCDay() : base.getDay();
	addCalendarDays(next, 7 - ((today + 6) % 7) + ((targetDay + 6) % 7), useUTC);
	return applyTime(next, parseTime(timeInput), defaultHour(timeInput), useUTC);
}

function yearOf(date: Date, useUTC: boolean) {
	return useUTC ? date.getUTCFullYear() : date.getFullYear();
}

function createDate(year: number, month: number, day: number, useUTC: boolean) {
	return useUTC ? new Date(Date.UTC(year, month, day)) : new Date(year, month, day);
}

function isExactDate(date: Date, year: number, month: number, day: number, useUTC: boolean) {
	return (
		yearOf(date, useUTC) === year &&
		(useUTC ? date.getUTCMonth() : date.getMonth()) === month &&
		(useUTC ? date.getUTCDate() : date.getDate()) === day
	);
}

function addCalendarDays(date: Date, days: number, useUTC: boolean) {
	if (useUTC) date.setUTCDate(date.getUTCDate() + days);
	else date.setDate(date.getDate() + days);
}

function addCalendarYears(date: Date, years: number, useUTC: boolean) {
	if (useUTC) date.setUTCFullYear(date.getUTCFullYear() + years);
	else date.setFullYear(date.getFullYear() + years);
}

export function parseNaturalScheduleInput(
	input: string,
	now = new Date(),
	timeZone?: string
): ParsedScheduleInput | null {
	const normalized = input
		.trim()
		.toLowerCase()
		.replace(/[,]+/g, ' ')
		.replace(/\s+/g, ' ')
		.replace(/o['’]clock/g, 'oclock')
		.replace(/\b(?:the )?day after tomorrow\b/, 'in 2 days')
		.replace(/\b(\d{1,2})(?:st|nd|rd|th)\b/g, '$1')
		.replace(/\b(\d{1,2}) (?:of )?([a-z]+)\b/g, (phrase, day, word) =>
			MONTH_INDEXES.has(word) ? `${word} ${day}` : phrase
		);
	if (!normalized) return null;
	const useUTC = Boolean(timeZone);
	const referenceNow = timeZone ? workspaceWallClock(now, timeZone) : now;

	const relativeClock = normalized.match(
		/^in\s+(\d+)\s*(days?|d|weeks?|w)\s+(?:at\s+)?(noon|midnight|\d{1,2}(?::\d{2})?\s*(?:am|pm)?)$/
	);
	if (relativeClock) {
		const time = parseTime(relativeClock[3]);
		const days = Number(relativeClock[1]) * (relativeClock[2].startsWith('w') ? 7 : 1);
		if (!time || !Number.isSafeInteger(days)) return null;
		const date = new Date(referenceNow);
		addCalendarDays(date, days, useUTC);
		if (!Number.isFinite(date.getTime())) return null;
		return parsed(applyTime(date, time, 9, useUTC), useUTC);
	}

	const relativeMatch = normalized.match(
		/^in\s+(\d+)\s*(minutes?|mins?|m|hours?|hrs?|h|days?|d|weeks?|w)$/
	);
	if (relativeMatch) {
		const amount = Number.parseInt(relativeMatch[1], 10);
		const unit = relativeMatch[2];
		if (timeZone && (unit.startsWith('m') || unit.startsWith('h'))) {
			const milliseconds = amount * (unit.startsWith('m') ? 60_000 : 3_600_000);
			return parsedInstant(new Date(now.getTime() + milliseconds), timeZone);
		}
		const next = new Date(referenceNow);
		if (unit.startsWith('m')) next.setMinutes(next.getMinutes() + amount);
		else if (unit.startsWith('h')) next.setHours(next.getHours() + amount);
		else if (unit.startsWith('d')) addCalendarDays(next, amount, useUTC);
		else addCalendarDays(next, amount * 7, useUTC);
		if (useUTC) next.setUTCSeconds(0, 0);
		else next.setSeconds(0, 0);
		return parsed(next, useUTC);
	}

	// Do not silently drop an invalid relative date and schedule by clock alone.
	if (/^in\s/.test(normalized)) return null;
	// A word nobody reads could be the day, the month or "evening": ask again instead of guessing.
	if (!understands(normalized)) return null;

	const tomorrowMatch = /\btomorrow\b/.test(normalized);
	const todayMatch = /\btoday\b/.test(normalized);
	const tonightMatch = /\btonight\b/.test(normalized);
	if (tomorrowMatch || todayMatch || tonightMatch) {
		const next = new Date(referenceNow);
		if (tomorrowMatch) addCalendarDays(next, 1, useUTC);
		const time = parseTime(normalized);
		if (!time && /\d/.test(normalized)) return null;
		const candidate = applyTime(next, time, defaultHour(normalized), useUTC);
		if (!tomorrowMatch && candidate.getTime() <= referenceNow.getTime()) {
			addCalendarDays(candidate, 1, useUTC);
		}
		return parsed(candidate, useUTC);
	}

	const monthMatch = normalized.match(
		/\b(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|jun(?:e)?|jul(?:y)?|aug(?:ust)?|sep(?:t|tember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\s+(\d{1,2})(?:\s+(\d{4}))?\b/
	);
	// "friday 1 jan" is that date, not the coming friday.
	const weekdayMatch = monthMatch
		? null
		: normalized.match(
				/\b(next\s+(week\s+(?:on\s+)?)?)?(sun(?:day)?|mon(?:day)?|tue(?:s|sday)?|wed(?:nesday)?|thu(?:rs|rsday)?|fri(?:day)?|sat(?:urday)?)\b/
			);
	if (weekdayMatch) {
		const weekday = WEEKDAY_INDEXES.get(weekdayMatch[3]);
		if (weekday !== undefined) {
			const rest = normalized.replace(weekdayMatch[0], '');
			if (/\d/.test(rest) && !parseTime(rest)) return null;
			return parsed(
				weekdayMatch[2]
					? weekdayOfNextWeek(referenceNow, weekday, rest, useUTC)
					: nextWeekday(referenceNow, weekday, !!weekdayMatch[1], rest, useUTC),
				useUTC
			);
		}
	}

	const isoDateTimeMatch = normalized.match(
		/\b(\d{4})-(\d{2})-(\d{2})(?:t|\s+)(\d{1,2}):(\d{2})\b/
	);
	if (isoDateTimeMatch) {
		const year = Number.parseInt(isoDateTimeMatch[1], 10);
		const month = Number.parseInt(isoDateTimeMatch[2], 10) - 1;
		const day = Number.parseInt(isoDateTimeMatch[3], 10);
		const hour = Number.parseInt(isoDateTimeMatch[4], 10);
		const minute = Number.parseInt(isoDateTimeMatch[5], 10);
		if (
			month < 0 ||
			month > 11 ||
			day < 1 ||
			day > 31 ||
			hour < 0 ||
			hour > 23 ||
			minute < 0 ||
			minute > 59
		) {
			return null;
		}
		const candidateDate = createDate(year, month, day, useUTC);
		if (!isExactDate(candidateDate, year, month, day, useUTC)) return null;
		return parsed(applyTime(candidateDate, { hour, minute }, 9, useUTC), useUTC);
	}

	if (monthMatch) {
		const month = MONTH_INDEXES.get(monthMatch[1]);
		const day = Number.parseInt(monthMatch[2], 10);
		const explicitYear = monthMatch[3] ? Number.parseInt(monthMatch[3], 10) : null;
		if (month !== undefined && day >= 1 && day <= 31) {
			const year = explicitYear ?? yearOf(referenceNow, useUTC);
			const candidate = createDate(year, month, day, useUTC);
			if (!isExactDate(candidate, year, month, day, useUTC)) return null;
			const rest = normalized.replace(monthMatch[0], '');
			const time = parseTime(rest);
			if (!time && /\d/.test(rest)) return null;
			const withTime = applyTime(candidate, time, defaultHour(rest), useUTC);
			if (!explicitYear && withTime.getTime() <= referenceNow.getTime()) {
				addCalendarYears(withTime, 1, useUTC);
				if (!isExactDate(withTime, year + 1, month, day, useUTC)) return null;
			}
			return parsed(withTime, useUTC);
		}
	}

	const slashDateMatch = normalized.match(/\b(\d{1,2})\/(\d{1,2})(?:\/(\d{2,4}))?\b/);
	if (slashDateMatch) {
		const month = Number.parseInt(slashDateMatch[1], 10) - 1;
		const day = Number.parseInt(slashDateMatch[2], 10);
		let year = slashDateMatch[3]
			? Number.parseInt(slashDateMatch[3], 10)
			: yearOf(referenceNow, useUTC);
		if (year < 100) year += 2000;
		if (month >= 0 && month <= 11 && day >= 1 && day <= 31) {
			const candidateDate = createDate(year, month, day, useUTC);
			if (!isExactDate(candidateDate, year, month, day, useUTC)) return null;
			const rest = normalized.replace(slashDateMatch[0], '');
			const time = parseTime(rest);
			if (!time && /\d/.test(rest)) return null;
			const candidate = applyTime(candidateDate, time, defaultHour(rest), useUTC);
			if (!slashDateMatch[3] && candidate.getTime() <= referenceNow.getTime()) {
				addCalendarYears(candidate, 1, useUTC);
				if (!isExactDate(candidate, year + 1, month, day, useUTC)) return null;
			}
			return parsed(candidate, useUTC);
		}
	}

	// Only a clock time on its own means "the next time it is that late".
	const clockAlone =
		/^(?:at )?(?:noon|midnight|\d{1,2}(?::\d{2})?\s*(?:am|pm|oclock)?)(?: in the (?:morning|afternoon|evening))?$/;
	const time = clockAlone.test(normalized) ? parseTime(normalized) : null;
	if (time) {
		const candidate = applyTime(referenceNow, time, 9, useUTC);
		if (candidate.getTime() <= referenceNow.getTime()) {
			addCalendarDays(candidate, 1, useUTC);
		}
		return parsed(candidate, useUTC);
	}

	return null;
}
