// PostMovo fork: the Insights PDF report. Each section is drawn on an A4
// canvas from the numbers the page already shows, then the pages go through
// the Image Editor's JPEG-page PDF builder.
import { getTextDirection } from '#lib/paraglide/runtime.js';
import { buildPdfFromJpegPages, type PdfImagePage } from '#lib/pdf-export.ts';
import { fitText, wrapText } from './report-text.ts';

export type ReportSection = 'summary' | 'top' | 'performance';

export interface ReportKpi {
	label: string;
	value: string;
	/** The change with its sign: + or −. */
	delta?: string;
}

export interface ReportSeries {
	label: string;
	points: { date: string; value: number }[];
}

export interface ReportPost {
	meta: string;
	text: string;
	views: string;
	engagement: string;
}

export interface ReportRow {
	cells: string[];
}

/** The numbers on screen, ready to print. Shared by the PDF and Markdown. */
export interface ReportContent {
	subtitle: string;
	compared: string;
	labels: {
		summary: string;
		top: string;
		performance: string;
		views: string;
		engagement: string;
		notAvailable: string;
		noData: string;
		page: (page: number, total: number) => string;
	};
	kpis: ReportKpi[];
	series: ReportSeries[];
	posts: ReportPost[];
	table: { head: string[]; rows: ReportRow[] };
}

export interface ReportInput extends ReportContent {
	name: string;
	logo?: HTMLImageElement;
	footer: string;
	sections: ReportSection[];
}

// A4 at 96 CSS px per inch, drawn at twice that for print.
const pageWidth = 794;
const pageHeight = 1123;
const scale = 2;
const margin = 64;
const ink = '#16161a';
const muted = '#6b6b76';
const line = '#e4e4ea';
const accent = '#612bd3';
const rose = '#15803d';
const fell = '#b91c1c';
const font = 'system-ui, -apple-system, "Segoe UI", Roboto, sans-serif';

type Ctx = CanvasRenderingContext2D;

// Arabic is read from the right: its pages are drawn in a mirror, and only words and pictures
// are turned back. So `x` is the distance from the edge where a line starts, in every language.
const mirrored = () => getTextDirection() === 'rtl';

function turnedBack(ctx: Ctx, x: number, width: number, draw: (x: number) => void) {
	if (!mirrored()) return draw(x);
	ctx.save();
	ctx.translate(x + width, 0);
	ctx.scale(-1, 1);
	draw(0);
	ctx.restore();
}

const strong = /[\p{L}\u200e\u200f]/u;
const rightToLeft = /[\u0590-\u08ff\u200f\ufb1d-\ufdff\ufe70-\ufefc]/;
const isolatedParts = /\u2068[^\u2069]*\u2069/gu;
/** A text runs the way its first letter outside isolated parts does, as with `dir="auto"`. */
const runsLeft = (value: string) =>
	rightToLeft.test(strong.exec(value.replace(isolatedParts, ''))?.[0] ?? '');

function newPage() {
	const canvas = document.createElement('canvas');
	canvas.width = pageWidth * scale;
	canvas.height = pageHeight * scale;
	const ctx = canvas.getContext('2d');
	if (!ctx) throw new Error('Unable to draw the report.');
	ctx.scale(scale, scale);
	ctx.fillStyle = '#ffffff';
	ctx.fillRect(0, 0, pageWidth, pageHeight);
	ctx.textBaseline = 'alphabetic';
	if (mirrored()) {
		ctx.translate(pageWidth, 0);
		ctx.scale(-1, 1);
	}
	return { canvas, ctx };
}

function text(
	ctx: Ctx,
	value: string,
	x: number,
	y: number,
	size: number,
	color = ink,
	weight = 400
) {
	ctx.font = `${weight} ${size}px ${font}`;
	ctx.fillStyle = color;
	ctx.direction = runsLeft(value) ? 'rtl' : 'ltr';
	ctx.textAlign = mirrored() ? 'right' : 'left';
	turnedBack(ctx, x, 0, (start) => ctx.fillText(value, start, y));
}

function fit(ctx: Ctx, value: string, width: number) {
	return fitText((part) => ctx.measureText(part).width, value, width);
}

function wrap(ctx: Ctx, value: string, width: number, lines: number) {
	// Every line runs the way the whole text does.
	const mark = runsLeft(value) ? '\u200f' : '\u200e';
	return wrapText((part) => ctx.measureText(part).width, value, width, lines).map(
		(part) => mark + part
	);
}

function box(ctx: Ctx, x: number, y: number, w: number, h: number) {
	ctx.strokeStyle = line;
	ctx.lineWidth = 1;
	ctx.beginPath();
	ctx.roundRect(x + 0.5, y + 0.5, w - 1, h - 1, 8);
	ctx.stroke();
}

function footer(ctx: Ctx, left: string, right: string) {
	ctx.fillStyle = line;
	ctx.fillRect(margin, pageHeight - 56, pageWidth - margin * 2, 1);
	text(ctx, left, margin, pageHeight - 32, 11, muted);
	ctx.font = `400 11px ${font}`;
	const width = ctx.measureText(right).width;
	text(ctx, right, pageWidth - margin - width, pageHeight - 32, 11, muted);
}

function heading(ctx: Ctx, title: string, subtitle: string) {
	text(ctx, title, margin, margin + 24, 24, ink, 700);
	if (subtitle) text(ctx, subtitle, margin, margin + 50, 12, muted);
	return margin + 80;
}

function chart(
	ctx: Ctx,
	series: ReportSeries,
	x: number,
	y: number,
	w: number,
	h: number,
	empty: string
) {
	box(ctx, x, y, w, h);
	text(ctx, series.label, x + 14, y + 24, 12, muted);
	const points = series.points;
	const left = x + 14;
	const top = y + 40;
	const width = w - 28;
	const height = h - 60;
	if (points.length < 2) {
		text(ctx, empty, left, top + height / 2, 12, muted);
		return;
	}
	const values = points.map((point) => point.value);
	const min = Math.min(0, ...values);
	const max = Math.max(...values, min + 1);
	ctx.strokeStyle = line;
	ctx.beginPath();
	ctx.moveTo(left, top + height + 0.5);
	ctx.lineTo(left + width, top + height + 0.5);
	ctx.stroke();
	ctx.strokeStyle = accent;
	ctx.lineWidth = 2;
	ctx.lineJoin = 'round';
	ctx.beginPath();
	// Time runs from left to right in every language, as in the charts of the app.
	const days = mirrored() ? points.toReversed() : points;
	days.forEach((point, index) => {
		const px = left + (index / (days.length - 1)) * width;
		const py = top + height - ((point.value - min) / (max - min)) * height;
		if (index === 0) ctx.moveTo(px, py);
		else ctx.lineTo(px, py);
	});
	ctx.stroke();
	ctx.lineWidth = 1;
	text(ctx, days[0].date, left, y + h - 8, 10, muted);
	ctx.font = `400 10px ${font}`;
	const last = days[days.length - 1].date;
	text(ctx, last, left + width - ctx.measureText(last).width, y + h - 8, 10, muted);
}

function drawCover(input: ReportInput) {
	const { canvas, ctx } = newPage();
	let y = 260;
	const { logo } = input;
	if (logo) {
		const size = 96;
		const ratio = logo.naturalWidth / logo.naturalHeight || 1;
		const w = ratio >= 1 ? size : size * ratio;
		const h = ratio >= 1 ? size / ratio : size;
		turnedBack(ctx, margin, w, (x) => ctx.drawImage(logo, x, y - h, w, h));
		y += 40;
	}
	ctx.font = `700 34px ${font}`;
	const title = wrap(ctx, input.name, pageWidth - margin * 2, 3);
	for (const part of title) {
		text(ctx, part, margin, y + 34, 34, ink, 700);
		y += 44;
	}
	ctx.font = `400 14px ${font}`;
	for (const part of wrap(ctx, input.subtitle, pageWidth - margin * 2, 3)) {
		text(ctx, part, margin, y + 22, 14, muted);
		y += 22;
	}
	return { canvas, ctx };
}

function drawSummary(input: ReportInput) {
	const { canvas, ctx } = newPage();
	let y = heading(ctx, input.labels.summary, input.compared);
	const columns = 3;
	const gap = 12;
	const tileW = (pageWidth - margin * 2 - gap * (columns - 1)) / columns;
	const tileH = 78;
	input.kpis.forEach((kpi, index) => {
		const x = margin + (index % columns) * (tileW + gap);
		const ty = y + Math.floor(index / columns) * (tileH + gap);
		box(ctx, x, ty, tileW, tileH);
		text(ctx, kpi.label, x + 14, ty + 26, 12, muted);
		if (kpi.value) {
			text(ctx, kpi.value, x + 14, ty + 58, 22, ink, 700);
			if (kpi.delta) {
				ctx.font = `700 22px ${font}`;
				const width = ctx.measureText(kpi.value).width;
				const color = kpi.delta.includes('−') ? fell : rose;
				text(ctx, kpi.delta, x + 22 + width, ty + 58, 12, color, 600);
			}
		} else {
			text(ctx, input.labels.notAvailable, x + 14, ty + 56, 13, muted);
		}
	});
	y += Math.ceil(input.kpis.length / columns) * (tileH + gap) + 16;
	for (const series of input.series) {
		chart(ctx, series, margin, y, pageWidth - margin * 2, 250, input.labels.noData);
		y += 270;
	}
	return { canvas, ctx };
}

function drawTop(input: ReportInput) {
	const { canvas, ctx } = newPage();
	let y = heading(ctx, input.labels.top, input.subtitle);
	if (!input.posts.length) {
		text(ctx, input.labels.noData, margin, y + 10, 13, muted);
		return { canvas, ctx };
	}
	const valueW = 90;
	const textW = pageWidth - margin * 2 - 40 - valueW * 2;
	text(ctx, input.labels.views, pageWidth - margin - valueW * 2, y, 11, muted);
	text(ctx, input.labels.engagement, pageWidth - margin - valueW, y, 11, muted);
	y += 14;
	input.posts.slice(0, 10).forEach((post, index) => {
		ctx.fillStyle = line;
		ctx.fillRect(margin, y, pageWidth - margin * 2, 1);
		text(ctx, `#${index + 1}`, margin, y + 28, 13, muted, 700);
		ctx.font = `400 11px ${font}`;
		text(ctx, fit(ctx, post.meta, textW), margin + 40, y + 24, 11, muted);
		ctx.font = `400 13px ${font}`;
		const lines = wrap(ctx, post.text, textW, 2);
		lines.forEach((part, line) => text(ctx, part, margin + 40, y + 44 + line * 18, 13));
		text(ctx, post.views, pageWidth - margin - valueW * 2, y + 30, 14, ink, 700);
		text(ctx, post.engagement, pageWidth - margin - valueW, y + 30, 14, ink, 700);
		y += 76;
	});
	return { canvas, ctx };
}

/** What fits on a page above the footer. */
const performanceRows = 24;

function drawPerformance(input: ReportInput, rows: ReportRow[]) {
	const { canvas, ctx } = newPage();
	let y = heading(ctx, input.labels.performance, input.compared);
	const { head } = input.table;
	if (!rows.length) {
		text(ctx, input.labels.noData, margin, y + 10, 13, muted);
		return { canvas, ctx };
	}
	const first = 220;
	const rest = (pageWidth - margin * 2 - first) / (head.length - 1);
	const columnX = (index: number) => (index === 0 ? margin : margin + first + rest * index);
	const gap = 12;
	const drawRow = (cells: string[], color: string, size: number, weight: number, lines = 1) => {
		let height = 0;
		cells.forEach((cell, index) => {
			ctx.font = `${weight} ${size}px ${font}`;
			const width = (index === 0 ? first : rest) - gap;
			const parts = lines > 1 ? wrap(ctx, cell, width, lines) : [fit(ctx, cell, width)];
			parts.forEach((part, line) => {
				const y0 = y + line * (size + 4);
				const x0 = index === 0 ? margin : columnX(index) - ctx.measureText(part).width;
				text(ctx, part, x0, y0, size, color, weight);
			});
			height = Math.max(height, parts.length);
		});
		return height * (size + 4);
	};
	y += drawRow(head, muted, 11, 500, 2) - 4;
	for (const row of rows) {
		ctx.fillStyle = line;
		ctx.fillRect(margin, y, pageWidth - margin * 2, 1);
		y += 26;
		drawRow(row.cells, ink, 13, 400);
		y += 10;
	}
	return { canvas, ctx };
}

async function toPage(canvas: HTMLCanvasElement): Promise<PdfImagePage> {
	const blob = await new Promise<Blob>((resolve, reject) =>
		canvas.toBlob(
			(result) => (result ? resolve(result) : reject(new Error('Unable to draw the report.'))),
			'image/jpeg',
			0.92
		)
	);
	return {
		jpegBytes: new Uint8Array(await blob.arrayBuffer()),
		pixelWidth: canvas.width,
		pixelHeight: canvas.height,
		pageWidthPx: pageWidth,
		pageHeightPx: pageHeight
	};
}

/** Draws the report and returns the PDF file. */
export async function buildReportPdf(input: ReportInput): Promise<Blob> {
	const drawn = [drawCover(input)];
	if (input.sections.includes('summary')) drawn.push(drawSummary(input));
	if (input.sections.includes('top')) drawn.push(drawTop(input));
	if (input.sections.includes('performance')) {
		const { rows } = input.table;
		// Without channels there is still one page, which says so.
		for (let start = 0; start === 0 || start < rows.length; start += performanceRows) {
			drawn.push(drawPerformance(input, rows.slice(start, start + performanceRows)));
		}
	}
	drawn.forEach(({ ctx }, index) => {
		footer(
			ctx,
			index === 0 ? input.footer : input.name,
			input.labels.page(index + 1, drawn.length)
		);
	});
	const pages = await Promise.all(drawn.map(({ canvas }) => toPage(canvas)));
	return new Blob([buildPdfFromJpegPages(pages)], { type: 'application/pdf' });
}
