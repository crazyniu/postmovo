import { describe, expect, it } from 'vitest';
import { parseNaturalScheduleInput } from '../../components/compose/schedule-language';
import { toSchedulePhrase } from './schedule-phrases';

// Wednesday, 23 December 2026, 10:30 in Taipei.
const now = new Date('2026-12-23T02:30:00Z');

function read(input: string, locale: string): string | null {
	const at = parseNaturalScheduleInput(toSchedulePhrase(input, locale), now, 'Asia/Taipei');
	return at && `${at.date.toString()} ${at.time}`;
}

describe('schedule phrases in the language of the app', () => {
	it.each([
		// The examples each language shows in the field itself.
		['zh-CN', '明天上午 9 点', '2026-12-24 09:00'],
		['zh-CN', '3 小时后', '2026-12-23 13:30'],
		['ar-EG', 'غدًا في 9 صباحًا', '2026-12-24 09:00'],
		['ar-EG', 'بعد 3 ساعات', '2026-12-23 13:30'],
		['de-DE', 'morgen um 9 Uhr', '2026-12-24 09:00'],
		['de-DE', 'in 3 Stunden', '2026-12-23 13:30'],
		['es-ES', 'mañana a las 9', '2026-12-24 09:00'],
		['es-ES', 'en 3 horas', '2026-12-23 13:30'],
		['fr-FR', 'demain à 9h', '2026-12-24 09:00'],
		['fr-FR', 'dans 3 heures', '2026-12-23 13:30'],
		['it-IT', 'domani alle 9:00', '2026-12-24 09:00'],
		['it-IT', 'tra 3 ore', '2026-12-23 13:30'],
		['ja-JP', '明日の9時', '2026-12-24 09:00'],
		['ja-JP', '3時間後', '2026-12-23 13:30'],
		['ko-KR', '내일 오전 9시', '2026-12-24 09:00'],
		['ko-KR', '3시간 후', '2026-12-23 13:30'],
		['pt-BR', 'amanhã às 9h', '2026-12-24 09:00'],
		['pt-BR', 'em 3 horas', '2026-12-23 13:30'],
		['tr-TR', "yarın sabah 9'da", '2026-12-24 09:00'],
		['tr-TR', '3 saat sonra', '2026-12-23 13:30'],
		// Afternoons, weekdays and dates.
		['zh-CN', '后天下午三点半', '2026-12-25 15:30'],
		['zh-CN', '今晚八点', '2026-12-23 20:00'],
		['zh-CN', '明早 8:15', '2026-12-24 08:15'],
		['zh-CN', '周五晚上7点', '2026-12-25 19:00'],
		['zh-CN', '明天晚上20点', '2026-12-24 20:00'],
		['ja-JP', '明日の夜9時', '2026-12-24 21:00'],
		['ko-KR', '내일 밤 10시', '2026-12-24 22:00'],
		['es-ES', 'mañana a las 10 de la noche', '2026-12-24 22:00'],
		['pt-BR', 'amanhã às 8 da noite', '2026-12-24 20:00'],
		['tr-TR', 'yarın gece 11', '2026-12-24 23:00'],
		['zh-CN', '下周五上午10点', '2027-01-01 10:00'],
		['zh-TW', '下禮拜一下午兩點', '2026-12-28 14:00'],
		['zh-CN', '12月31日 23:30', '2026-12-31 23:30'],
		['zh-CN', '十二月二十五号中午十二点', '2026-12-25 12:00'],
		['zh-CN', '半小时后', '2026-12-23 11:00'],
		['zh-CN', '两天后上午9点', '2026-12-25 09:00'],
		['zh-CN', '１５：３０', '2026-12-23 15:30'],
		['de-DE', 'übermorgen um 15:30 Uhr', '2026-12-25 15:30'],
		['de-DE', 'am 31. Dezember um 18 Uhr', '2026-12-31 18:00'],
		['es-ES', 'el viernes a las 7 de la tarde', '2026-12-25 19:00'],
		['es-ES', 'mañana a las 9 de la mañana', '2026-12-24 09:00'],
		['fr-FR', 'vendredi prochain à 15h30', '2026-12-25 15:30'],
		['fr-FR', 'demain après-midi à 3h', '2026-12-24 15:00'],
		['it-IT', 'dopodomani alle 18', '2026-12-25 18:00'],
		['ja-JP', '来週の月曜日 午後3時半', '2026-12-28 15:30'],
		['ko-KR', '다음 주 금요일 오후 2시 30분', '2027-01-01 14:30'],
		['pt-PT', 'sexta-feira às 15h', '2026-12-25 15:00'],
		['tr-TR', "cuma günü 15:30'da", '2026-12-25 15:30'],
		['de-DE', '31.12. um 9 Uhr', '2026-12-31 09:00'],
		['it-IT', '10/01 alle 9.30', '2027-01-10 09:30'],
		['es-ES', 'viernes 1 de enero a las 18h', '2027-01-01 18:00'],
		['zh-CN', '1月1日周五上午9点', '2027-01-01 09:00'],
		// English works in every language.
		['de-DE', 'tomorrow at 9am', '2026-12-24 09:00'],
		['zh-CN', 'in 3 hours', '2026-12-23 13:30'],
		['ru-RU', 'next friday 15:00', '2026-12-25 15:00']
	])('%s "%s" is %s', (locale, input, expected) => {
		expect(read(input, locale)).toBe(expected);
	});

	it.each([
		['zh-CN', '元旦上午 9 点'],
		['zh-CN', '明天下班后 9 点'],
		['de-DE', 'Heiligabend um 9 Uhr'],
		['ru-RU', 'завтра в 9'],
		['zh-CN', '明天 26 点'],
		['zh-CN', '明天 13月1日'],
		// Midnight or the small hours, of this day or the next: never noon.
		['zh-CN', '今晚12点'],
		['zh-CN', '明天晚上十二点半'],
		['zh-CN', '周五晚上1点'],
		['ja-JP', '明日の夜12時'],
		['ja-JP', '今夜1時'],
		['ko-KR', '내일 밤 12시'],
		['es-ES', 'mañana a las 12 de la noche'],
		['pt-BR', 'amanhã às 12 da noite'],
		['tr-TR', 'yarın gece 1']
	])('%s "%s" asks again instead of guessing the day', (locale, input) => {
		expect(read(input, locale)).toBeNull();
	});
});
