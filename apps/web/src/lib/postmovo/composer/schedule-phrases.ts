/**
 * The schedule field reads English phrases. This turns the everyday phrases of the other
 * languages into those, so "明天上午 9 点" and "morgen um 9 Uhr" mean what they say.
 * Words no rule knows stay in the text; the parser then refuses it instead of guessing.
 */
type Rule = [pattern: RegExp, english: string | ((...groups: string[]) => string)];

const WEEKDAYS = [
	'sunday',
	'monday',
	'tuesday',
	'wednesday',
	'thursday',
	'friday',
	'saturday'
] as const;
const MONTHS = [
	'jan',
	'feb',
	'mar',
	'apr',
	'may',
	'jun',
	'jul',
	'aug',
	'sep',
	'oct',
	'nov',
	'dec'
] as const;

/** Whole words only: `\b` does not know accented or non-Latin letters. */
function word(source: string): RegExp {
	return new RegExp(`(?<![\\p{L}\\p{N}])(?:${source})(?![\\p{L}\\p{N}])`, 'gu');
}

type Half = 'am' | 'pm' | 'night';

/** A word the parser does not know, so it asks again instead of guessing. */
const UNCLEAR = ' unclear ';

/** " at 21:00 "; a clock the parser refuses stays refused. */
function clock(hour: string, minute = '', half: Half | '' = ''): string {
	let value = Number(hour);
	if (half === 'night') {
		// Twelve or two at night can be the end of that day or the start of it.
		if (value < 5 || value === 12) return UNCLEAR;
		half = 'pm';
	}
	if (half === 'pm' && value < 12) value += 12;
	if (half === 'am' && value === 12) value = 0;
	return ` at ${String(value).padStart(2, '0')}:${(minute || '00').padStart(2, '0')} `;
}

function monthDay(month: string, day: string, year = ''): string {
	const name = MONTHS[Number(month) - 1];
	return name ? ` ${name} ${day} ${year} ` : UNCLEAR;
}

function weekdays(words: string[], pattern: (source: string) => RegExp = word): Rule[] {
	return words.map((source, index) => [pattern(source), ` ${WEEKDAYS[index]} `]);
}

const HAN_DIGITS = '零一二三四五六七八九';

/** 十二 → 12, 二十五 → 25, 两 → 2. */
function hanNumber(text: string): string {
	const [tens, ones] = text.replace(/[两兩]/g, '二').split('十');
	if (ones === undefined) return String(HAN_DIGITS.indexOf(tens));
	return String((tens ? HAN_DIGITS.indexOf(tens) : 1) * 10 + (ones ? HAN_DIGITS.indexOf(ones) : 0));
}

const ZH_HALVES = new Map<string, Half>([
	['凌晨', 'am'],
	['清晨', 'am'],
	['早上', 'am'],
	['早晨', 'am'],
	['上午', 'am'],
	['早', 'am'],
	['中午', 'pm'],
	['下午', 'pm'],
	['傍晚', 'pm'],
	['晚上', 'night'],
	['晚', 'night']
]);

const ZH: Rule[] = [
	[/明早/g, '明天早上'],
	[/今早/g, '今天早上'],
	[/明晚/g, '明天晚上'],
	[/今晚/g, '今天晚上'],
	[/(?:星期|礼拜|禮拜|周|週)[日天]/g, ' sunday '],
	[/(?:星期|礼拜|禮拜|周|週)([一二三四五六])/g, (day) => ` ${WEEKDAYS[HAN_DIGITS.indexOf(day)]} `],
	[
		/(?:[二三四五六七八九]?十[一二三四五六七八九]?|[一二两兩三四五六七八九])(?=\s*(?:分|个|個|小|钟|鐘|天|周|週|星|礼|禮|月|日|号|號|点|點|时|時))/g,
		(n) => hanNumber(n)
	],
	[/半\s*(?:个|個)?\s*(?:小时|小時|钟头|鐘頭)\s*(?:之后|之後|以后|以後|后|後)/g, ' in 30 minutes '],
	[/(\d+)\s*(?:分钟|分鐘|分)\s*(?:之后|之後|以后|以後|后|後)/g, ' in $1 minutes '],
	[
		/(\d+)\s*(?:个|個)?\s*(?:小时|小時|钟头|鐘頭)\s*(?:之后|之後|以后|以後|后|後)/g,
		' in $1 hours '
	],
	[/(\d+)\s*天\s*(?:之后|之後|以后|以後|后|後)/g, ' in $1 days '],
	[
		/(\d+)\s*(?:个|個)?\s*(?:星期|礼拜|禮拜|周|週)\s*(?:之后|之後|以后|以後|后|後)/g,
		' in $1 weeks '
	],
	[/大(?:后|後)天/g, ' in 3 days '],
	[/(?:后|後)天/g, ' in 2 days '],
	[/明[天日]/g, ' tomorrow '],
	[/今[天日]/g, ' today '],
	[
		/下(?:个|個)?(?:周|週|星期)?(?:的)?(?=\s*(?:sun|mon|tues|wednes|thurs|fri|satur)day)/g,
		' next week '
	],
	[/[这這本](?:个|個)?(?=\s*(?:sun|mon|tues|wednes|thurs|fri|satur)day)/g, ' '],
	[/(\d{4})\s*年\s*(\d{1,2})\s*月\s*(\d{1,2})\s*[日号號]?/g, (y, m, d) => monthDay(m, d, y)],
	[/(\d{1,2})\s*月\s*(\d{1,2})\s*[日号號]?/g, (m, d) => monthDay(m, d)],
	[
		/(凌晨|清晨|早上|早晨|上午|中午|下午|傍晚|晚上|早|晚)?\s*(\d{1,2})\s*(?:[:：]\s*(\d{1,2})|[点點时時]\s*(?:(\d{1,2})\s*分?|(半)|[钟鐘整])?)/g,
		(half, hour, minutes, spoken, halfPast) =>
			// 中午 11 点 is before noon, 凌晨 12 点 is midnight.
			clock(
				hour,
				halfPast ? '30' : minutes || spoken,
				half === '中午' && Number(hour) >= 10 ? '' : (ZH_HALVES.get(half) ?? '')
			)
	],
	[/中午/g, ' noon '],
	[/(?:早上|早晨|上午)/g, ' at 09:00 '],
	[/(?:晚上|傍晚)/g, ' at 20:00 '],
	[/在/g, ' ']
];

const JA_HALVES = new Map<string, Half>([
	['午前', 'am'],
	['朝', 'am'],
	['午後', 'pm'],
	['夕方', 'pm'],
	['夜', 'night']
]);

const JA: Rule[] = [
	[/(\d+)\s*分後/g, ' in $1 minutes '],
	[/(\d+)\s*時間後/g, ' in $1 hours '],
	[/(\d+)\s*日後/g, ' in $1 days '],
	[/(\d+)\s*週間後/g, ' in $1 weeks '],
	[/明後日|あさって/g, ' in 2 days '],
	[/明日|あした/g, ' tomorrow '],
	[/今日|きょう/g, ' today '],
	[/今[夜晩]/g, ' tonight '],
	[/来週の?/g, ' next week '],
	[/今週の?/g, ' '],
	...weekdays(['日', '月', '火', '水', '木', '金', '土'], (day) => new RegExp(`${day}曜日?`, 'g')),
	[/(?:(\d{4})\s*年\s*)?(\d{1,2})\s*月\s*(\d{1,2})\s*日/g, (y, m, d) => monthDay(m, d, y)],
	[
		/(午前|朝|午後|夜|夕方)?の?\s*(\d{1,2})\s*(?:[:：]\s*(\d{1,2})|時\s*(?:(\d{1,2})\s*分|(半))?)/g,
		(half, hour, minutes, spoken, halfPast) =>
			clock(hour, halfPast ? '30' : minutes || spoken, JA_HALVES.get(half) ?? '')
	],
	[/正午/g, ' noon '],
	[/[のに]/g, ' ']
];

const KO_HALVES = new Map<string, Half>([
	['오전', 'am'],
	['아침', 'am'],
	['오후', 'pm'],
	['저녁', 'pm'],
	['밤', 'night']
]);

const KO: Rule[] = [
	[/(\d+)\s*분\s*(?:후|뒤)에?/g, ' in $1 minutes '],
	[/(\d+)\s*시간\s*(?:후|뒤)에?/g, ' in $1 hours '],
	[/(\d+)\s*일\s*(?:후|뒤)에?/g, ' in $1 days '],
	[/(\d+)\s*주\s*(?:후|뒤)에?/g, ' in $1 weeks '],
	[/모레/g, ' in 2 days '],
	[/내일/g, ' tomorrow '],
	[/오늘\s*밤/g, ' tonight '],
	[/오늘/g, ' today '],
	[/다음\s*주/g, ' next week '],
	[/이번\s*주/g, ' '],
	...weekdays(['일', '월', '화', '수', '목', '금', '토'], (day) => new RegExp(`${day}요일`, 'g')),
	[/(?:(\d{4})\s*년\s*)?(\d{1,2})\s*월\s*(\d{1,2})\s*일/g, (y, m, d) => monthDay(m, d, y)],
	[
		/(오전|아침|오후|저녁|밤)?\s*(\d{1,2})\s*(?:[:：]\s*(\d{1,2})|시\s*(?:(\d{1,2})\s*분|(반))?)/g,
		(half, hour, minutes, spoken, halfPast) =>
			clock(hour, halfPast ? '30' : minutes || spoken, KO_HALVES.get(half) ?? '')
	],
	[/정오/g, ' noon '],
	[/에/g, ' ']
];

interface Words {
	in: string;
	/** "3 saat sonra" puts the word after the amount. */
	after?: string;
	minutes: string;
	hours: string;
	days: string;
	weeks: string;
	today: string;
	tonight: string;
	tomorrow: string;
	dayAfter: string;
	next: string;
	/** Sunday first. */
	weekdays: string[];
	/** January first. */
	months: string[];
	/** Parts of the day after or before the hour. */
	am: string;
	pm: string;
	night?: string;
	noon: string;
	/** Joining words without a meaning of their own here. */
	filler: string;
	/** What stands between or after the hour and minutes besides ":". */
	hourMark: string;
}

function rules(words: Words): Rule[] {
	const amount = (unit: string): RegExp =>
		words.after
			? new RegExp(`(\\d+)\\s*(?:${unit})\\s+(?:${words.after})(?!\\p{L})`, 'gu')
			: new RegExp(`(?<!\\p{L})(?:${words.in})\\s+(\\d+)\\s*(?:${unit})(?!\\p{L})`, 'gu');
	const is = (text: string, source: string) => new RegExp(`^(?:${source})$`, 'u').test(text);
	const halfOf = (text = ''): Half | '' => {
		if (!text) return '';
		if (is(text, words.am)) return 'am';
		return words.night && is(text, words.night) ? 'night' : 'pm';
	};
	const time = `(\\d{1,2})(?:\\s*(?:${words.hourMark})(?!\\p{L})\\s*(\\d{2})?|[:.](\\d{2}))?`;
	const half = `(${[words.am, words.pm, words.night].filter(Boolean).join('|')})`;
	return [
		[amount(words.minutes), ' in $1 minutes '],
		[amount(words.hours), ' in $1 hours '],
		[amount(words.days), ' in $1 days '],
		[amount(words.weeks), ' in $1 weeks '],
		[word(words.dayAfter), ' in 2 days '],
		[word(words.tonight), ' tonight '],
		[
			new RegExp(
				`(?<![\\p{L}\\d])(\\d{1,2})\\.?\\s*(?:de\\s+)?(${words.months.join('|')})(?!\\p{L})\\.?(?:\\s*(?:de\\s+)?(\\d{4})(?!\\d))?`,
				'gu'
			),
			(day, month, year) =>
				monthDay(
					String(
						words.months.findIndex((name) => new RegExp(`^(?:${name})$`, 'u').test(month)) + 1
					),
					day,
					year
				)
		],
		// Day first, unlike the parser: 10/12 and 10.12. are the tenth of December.
		[
			/(?<![\d/.:])(\d{1,2})\/(\d{1,2})(?:\/(\d{4}))?(?!\d)/g,
			(day, month, year) => monthDay(month, day, year)
		],
		[
			/(?<![\d/.:])(\d{1,2})\.(\d{1,2})\.(\d{4})?(?!\d)/g,
			(day, month, year) => monthDay(month, day, year)
		],
		...weekdays(words.weekdays),
		// "nächsten Freitag" and "viernes próximo" both mean the parser's "next friday".
		[
			new RegExp(`(?<!\\p{L})(${WEEKDAYS.join('|')})\\s+(?:${words.next})(?!\\p{L})`, 'gu'),
			' next $1 '
		],
		[word(words.next), ' next '],
		[
			new RegExp(
				`(?<![\\p{L}\\d])${half}\\s+(?:(?:${words.filler})\\s*)*${time}(?![\\p{L}\\d])`,
				'gu'
			),
			(part, hour, marked, plain) => clock(hour, marked || plain, halfOf(part))
		],
		[
			new RegExp(`(?<![\\p{L}\\d:])${time}\\s*(?:(?:${words.filler})\\s+)*${half}(?!\\p{L})`, 'gu'),
			(hour, marked, plain, part) => clock(hour, marked || plain, halfOf(part))
		],
		[
			new RegExp(
				`(?<![\\p{L}\\d:])(\\d{1,2})\\s*(?:${words.hourMark})(?!\\p{L})\\s*(\\d{2})?(?!\\d)`,
				'gu'
			),
			(hour, minutes) => clock(hour, minutes)
		],
		[
			new RegExp(
				`(?<![\\p{L}\\d:.])(\\d{1,2})[:.](\\d{2})\\s*(?:${words.hourMark})?(?![\\p{L}\\d])`,
				'gu'
			),
			(hour, minutes) => clock(hour, minutes)
		],
		[word(words.tomorrow), ' tomorrow '],
		[word(words.today), ' today '],
		[word(words.noon), ' noon '],
		[word(words.filler), ' ']
	];
}

const DE = rules({
	in: 'in',
	minutes: 'minuten?|min\\.?',
	hours: 'stunden?|std\\.?',
	days: 'tagen?|tag',
	weeks: 'wochen?',
	today: 'heute',
	tonight: 'heute (?:abend|nacht)',
	tomorrow: 'morgen',
	dayAfter: 'übermorgen',
	next: 'nächste[nrms]?|kommende[nrms]?',
	weekdays: [
		'sonntag',
		'montag',
		'dienstag',
		'mittwoch',
		'donnerstag',
		'freitag',
		'samstag|sonnabend'
	],
	months: [
		'januar|jan',
		'februar|feb',
		'märz|mär',
		'april|apr',
		'mai',
		'juni|jun',
		'juli|jul',
		'august|aug',
		'september|sept?',
		'oktober|okt',
		'november|nov',
		'dezember|dez'
	],
	am: 'früh|vormittags?|morgens',
	pm: 'nachmittags?|abends?',
	noon: 'mittags?',
	filler: 'um|am|gegen|den',
	hourMark: 'uhr'
});

const ES = rules({
	in: 'en|dentro de',
	minutes: 'minutos?|min',
	hours: 'horas?|h',
	days: 'días?|dias?',
	weeks: 'semanas?',
	today: 'hoy',
	tonight: 'esta noche',
	tomorrow: 'mañana',
	dayAfter: 'pasado mañana',
	next: 'próximo|proximo|que viene',
	weekdays: [
		'domingo',
		'lunes',
		'martes',
		'miércoles|miercoles',
		'jueves',
		'viernes',
		'sábado|sabado'
	],
	months: [
		'enero|ene',
		'febrero|feb',
		'marzo|mar',
		'abril|abr',
		'mayo|may',
		'junio|jun',
		'julio|jul',
		'agosto|ago',
		'septiembre|sept?',
		'octubre|oct',
		'noviembre|nov',
		'diciembre|dic'
	],
	am: 'de la mañana|por la mañana|de la madrugada',
	pm: 'de la tarde|por la tarde',
	night: 'de la noche|por la noche',
	noon: 'al mediodía|mediodía|mediodia',
	filler: 'a las?|las|el|al',
	hourMark: 'horas?|hrs?|h'
});

const FR = rules({
	in: 'dans',
	minutes: 'minutes?|min',
	hours: 'heures?|h',
	days: 'jours?|j',
	weeks: 'semaines?',
	today: "aujourd[’']hui",
	tonight: 'ce soir',
	tomorrow: 'demain',
	dayAfter: 'après-demain|apres-demain',
	next: 'prochain|prochaine',
	weekdays: ['dimanche', 'lundi', 'mardi', 'mercredi', 'jeudi', 'vendredi', 'samedi'],
	months: [
		'janvier|janv',
		'février|fevrier|févr',
		'mars',
		'avril|avr',
		'mai',
		'juin',
		'juillet|juil',
		'août|aout',
		'septembre|sept',
		'octobre|oct',
		'novembre|nov',
		'décembre|decembre|déc'
	],
	am: 'du matin|le matin|matin',
	pm: "de l[’']après-midi|après-midi|du soir|le soir|soir",
	noon: 'à midi|midi',
	filler: 'à|vers|le',
	hourMark: 'heures?|h'
});

const IT = rules({
	in: 'tra|fra|in',
	minutes: 'minut[oi]|min',
	hours: 'or[ae]|h',
	days: 'giorn[oi]',
	weeks: 'settiman[ae]',
	today: 'oggi',
	tonight: 'stasera',
	tomorrow: 'domani',
	dayAfter: 'dopodomani',
	next: 'prossim[oa]',
	weekdays: [
		'domenica',
		'lunedì|lunedi',
		'martedì|martedi',
		'mercoledì|mercoledi',
		'giovedì|giovedi',
		'venerdì|venerdi',
		'sabato'
	],
	months: [
		'gennaio|gen',
		'febbraio|feb',
		'marzo|mar',
		'aprile|apr',
		'maggio|mag',
		'giugno|giu',
		'luglio|lug',
		'agosto|ago',
		'settembre|set',
		'ottobre|ott',
		'novembre|nov',
		'dicembre|dic'
	],
	am: 'di mattina|del mattino|mattina',
	pm: 'di pomeriggio|del pomeriggio|pomeriggio|di sera|sera',
	noon: 'a mezzogiorno|mezzogiorno',
	filler: "alle|alla|ore|il|all'",
	hourMark: 'h'
});

const PT = rules({
	in: 'em|daqui a|dentro de',
	minutes: 'minutos?|min',
	hours: 'horas?|h',
	days: 'dias?',
	weeks: 'semanas?',
	today: 'hoje',
	tonight: 'hoje à noite|hoje a noite|esta noite',
	tomorrow: 'amanhã|amanha',
	dayAfter: 'depois de amanhã|depois de amanha',
	next: 'próxim[oa]|proxim[oa]|que vem',
	weekdays: [
		'domingo',
		'segunda(?:-feira)?',
		'terça(?:-feira)?|terca(?:-feira)?',
		'quarta(?:-feira)?',
		'quinta(?:-feira)?',
		'sexta(?:-feira)?',
		'sábado|sabado'
	],
	months: [
		'janeiro|jan',
		'fevereiro|fev',
		'março|marco|mar',
		'abril|abr',
		'maio|mai',
		'junho|jun',
		'julho|jul',
		'agosto|ago',
		'setembro|set',
		'outubro|out',
		'novembro|nov',
		'dezembro|dez'
	],
	am: 'da manhã|de manhã|da madrugada',
	pm: 'da tarde|à tarde|de tarde',
	night: 'da noite|à noite',
	noon: 'ao meio-dia|meio-dia',
	filler: 'às|as|à|pelas|na|no|dia',
	hourMark: 'horas?|hrs?|h'
});

const TR = rules({
	in: '',
	after: 'sonra|içinde',
	minutes: 'dakika|dk',
	hours: 'saat|sa',
	days: 'gün',
	weeks: 'hafta',
	today: 'bugün',
	tonight: 'bu (?:akşam|gece)',
	tomorrow: 'yarın',
	dayAfter: 'öbür gün|ertesi gün',
	next: 'gelecek|önümüzdeki|haftaya',
	weekdays: ['pazar', 'pazartesi', 'salı', 'çarşamba', 'perşembe', 'cuma', 'cumartesi'],
	months: [
		'ocak',
		'şubat',
		'mart',
		'nisan',
		'mayıs',
		'haziran',
		'temmuz',
		'ağustos',
		'eylül',
		'ekim',
		'kasım',
		'aralık'
	],
	am: 'sabah',
	pm: 'öğleden sonra|akşam',
	night: 'gece',
	noon: 'öğlen|öğle',
	filler: 'saat|günü',
	// 9'da, 15:30'da: the ending only says "at".
	hourMark: "[’'](?:da|de|ta|te)"
});

const AR: Rule[] = [
	// The dual form carries the number.
	[/بعد\s+ساعتين/g, ' in 2 hours '],
	[/بعد\s+ساعة/g, ' in 1 hours '],
	[/بعد\s+يومين/g, ' in 2 days '],
	[/بعد\s+(\d+)\s*(?:دقائق|دقيقة)/g, ' in $1 minutes '],
	[/بعد\s+(\d+)\s*(?:ساعات|ساعة)/g, ' in $1 hours '],
	[/بعد\s+(\d+)\s*(?:أيام|يومًا|يوما|يوم)/g, ' in $1 days '],
	[/بعد\s+(\d+)\s*(?:أسابيع|أسبوعًا|أسبوع)/g, ' in $1 weeks '],
	[/بعد\s+(?:غدًا|غدا|غدٍ|غد)/g, ' in 2 days '],
	[/(?:غدًا|غدا|غدٍ|غد)/g, ' tomorrow '],
	[/الليلة/g, ' tonight '],
	[/اليوم/g, ' today '],
	...weekdays(
		['الأحد', '(?:الاثنين|الإثنين)', 'الثلاثاء', 'الأربعاء', 'الخميس', 'الجمعة', 'السبت'],
		(day) => new RegExp(`(?:يوم\\s+)?${day}`, 'g')
	),
	[
		/(\d{1,2})(?:[:٫](\d{2}))?\s*(صباحًا|صباحا|صباحاً|ص|مساءً|مساء|ظهرًا|ظهرا|عصرًا|م)(?!\p{L})/gu,
		(hour, minutes, half) => clock(hour, minutes, half.startsWith('ص') ? 'am' : 'pm')
	],
	[/(?:القادم|المقبل|في|الساعة|على)/g, ' ']
];

const LANGUAGES = new Map<string, Rule[]>([
	['ar', AR],
	['de', DE],
	['es', ES],
	['fr', FR],
	['it', IT],
	['ja', JA],
	['ko', KO],
	['pt', PT],
	['tr', TR],
	['zh', ZH]
]);

/** Full-width and Arabic digits typed by those keyboards. */
function plainDigits(text: string): string {
	return text
		.replace(/[０-９]/g, (digit) => String(digit.charCodeAt(0) - 0xff10))
		.replace(/[٠-٩]/g, (digit) => String(digit.charCodeAt(0) - 0x0660));
}

/** The phrase in the English the schedule parser reads; English passes through unchanged. */
export function toSchedulePhrase(input: string, locale: string): string {
	const language = LANGUAGES.get(locale.split('-')[0]);
	if (!language) return input;
	let phrase = plainDigits(input).toLocaleLowerCase(locale);
	for (const [pattern, english] of language) {
		phrase = phrase.replace(pattern, (...match: unknown[]) => {
			const offset = match.findIndex((part, index) => index > 0 && Number.isInteger(part));
			const groups = match.slice(0, offset).map((part) => (part ? String(part) : ''));
			if (english instanceof Function)
				return groups.length > 1 ? english(...groups.slice(1)) : english(groups[0]);
			return english.replace(/\$(\d)/g, (_, index) => groups[Number(index)] ?? '');
		});
	}
	return phrase.replace(/\s+/g, ' ').trim();
}
