import { afterEach, expect, it, vi } from 'vitest';
import { baseLocale, overwriteGetLocale } from '#lib/paraglide/runtime.js';
import { buildReportPdf, type ReportInput } from './report-pdf.ts';

afterEach(() => {
	overwriteGetLocale(() => baseLocale);
	vi.restoreAllMocks();
});

const report = (title: string): ReportInput => ({
	name: 'North Coffee',
	footer: 'PostMovo',
	sections: ['summary', 'top'],
	subtitle: '',
	compared: '',
	labels: {
		summary: title,
		top: 'Top',
		performance: '',
		views: 'Views',
		engagement: 'Engagement',
		notAvailable: '',
		noData: '',
		page: (page, total) => `${page} / ${total}`
	},
	kpis: [{ label: 'Followers', value: '1.2K', delta: '+25' }],
	series: [
		{
			label: 'Views',
			points: [
				{ date: 'first day', value: 1 },
				{ date: 'last day', value: 3 }
			]
		}
	],
	posts: [{ meta: '', text: 'A quiet morning.', views: '33', engagement: '4' }],
	table: { head: [], rows: [] }
});

/** Every text on the pages: where on the paper it is drawn, which way, and whether it is mirrored. */
async function drawnTexts(input: ReportInput) {
	const texts = new Map<string, { at: number; align: string; direction: string; turn: number }>();
	const fillText = CanvasRenderingContext2D.prototype.fillText;
	vi.spyOn(CanvasRenderingContext2D.prototype, 'fillText').mockImplementation(
		function (this: CanvasRenderingContext2D, text, x, y) {
			const matrix = this.getTransform();
			texts.set(text.replace(/[\u200e\u200f]/g, ''), {
				at: Math.round((matrix.transformPoint({ x, y }).x / this.canvas.width) * 794),
				align: this.textAlign,
				direction: this.direction,
				turn: Math.sign(matrix.a)
			});
			fillText.call(this, text, x, y);
		}
	);
	await buildReportPdf(input);
	return texts;
}

it('starts at the left margin of the page', async () => {
	const texts = await drawnTexts(report('Summary'));

	expect(texts.get('Summary')).toEqual({ at: 64, align: 'left', direction: 'ltr', turn: 1 });
});

it('starts an Arabic report at the right margin, with words that can be read', async () => {
	overwriteGetLocale(() => 'ar');
	const texts = await drawnTexts(report('الملخص'));

	expect(texts.get('الملخص')).toEqual({ at: 730, align: 'right', direction: 'rtl', turn: 1 });
	// People's words and signed numbers keep their own direction.
	expect(texts.get('A quiet morning.')).toMatchObject({ direction: 'ltr', turn: 1 });
	expect(texts.get('+25')).toMatchObject({ direction: 'ltr', turn: 1 });
	// The charts of the app run from left to right in every language.
	expect(texts.get('first day')?.at).toBeLessThan(texts.get('last day')?.at ?? 0);
});

for (const locale of ['en', 'ar'] as const) {
	for (const count of [0, 1, 24, 25, 100]) {
		it(`keeps ${count} performance channels in the ${locale} PDF, with repeated headings and page numbers`, async () => {
			overwriteGetLocale(() => locale);
			const rows = Array.from({ length: count }, (_, index) => ({
				cells: [`Channel ${index + 1}`, '1', '2', '3', '4', '5%']
			}));
			const input: ReportInput = {
				...report('Summary'),
				sections: ['performance'],
				table: { head: ['Channel', 'Posts', 'Followers', 'Engagement', 'Views', 'Rate'], rows }
			};
			const drawn: string[] = [];
			const fillText = CanvasRenderingContext2D.prototype.fillText;
			vi.spyOn(CanvasRenderingContext2D.prototype, 'fillText').mockImplementation(
				function (this: CanvasRenderingContext2D, text, x, y) {
					drawn.push(text);
					fillText.call(this, text, x, y);
				}
			);
			const pdf = await buildReportPdf(input);
			const pages = 1 + Math.max(1, Math.ceil(count / 24));
			expect(pdf.type).toBe('application/pdf');
			const contents = new TextDecoder().decode(await pdf.arrayBuffer());
			expect(contents.startsWith('%PDF-')).toBe(true);
			expect(contents.match(/\/Type \/Page\b/g)).toHaveLength(pages);
			expect(drawn.filter((text) => /^Channel \d+$/u.test(text))).toEqual(
				rows.map((row) => row.cells[0])
			);
			expect(drawn.filter((text) => /^(?:[\u200e\u200f])?Channel$/u.test(text))).toHaveLength(
				count ? pages - 1 : 0
			);
			expect(drawn.filter((text) => /^\d+ \/ \d+$/u.test(text))).toEqual(
				Array.from({ length: pages }, (_, index) => `${index + 1} / ${pages}`)
			);
		});
	}
}
