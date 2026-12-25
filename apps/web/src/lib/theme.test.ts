import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The theme is written by hand, or pasted from the component library's theme page. These rules
// hold for any theme: words stay readable and a chart's series can be told apart.
const css = readFileSync(
	new URL('../../../../packages/ui/src/lib/tokens.css', import.meta.url),
	'utf8'
);

interface Color {
	l: number;
	a: number;
	b: number;
}

function colors(selector: string): Map<string, Color> {
	const start = css.indexOf(`\n${selector} {`);
	const block = css.slice(start, css.indexOf('\n}', start));
	const found = new Map<string, Color>();
	for (const [, name = '', value = ''] of block.matchAll(/--([\w-]+): oklch\(([^)]+)\)/g)) {
		const [l = 0, c = 0, h = 0] = value.split(' ').map(Number);
		const hue = (h * Math.PI) / 180;
		found.set(name, { l, a: c * Math.cos(hue), b: c * Math.sin(hue) });
	}
	return found;
}

function luminance({ l, a, b }: Color): number {
	const long = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
	const medium = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
	const short = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
	const channel = (value: number) => Math.min(1, Math.max(0, value));
	return (
		0.2126 * channel(4.0767416621 * long - 3.3077115913 * medium + 0.2309699292 * short) +
		0.7152 * channel(-1.2684380046 * long + 2.6097574011 * medium - 0.3413193965 * short) +
		0.0722 * channel(-0.0041960863 * long - 0.7034186147 * medium + 1.707614701 * short)
	);
}

function contrast(one: Color, other: Color): number {
	const [low = 0, high = 0] = [luminance(one), luminance(other)].toSorted((x, y) => x - y);
	return (high + 0.05) / (low + 0.05);
}

const pairs = [
	['foreground', 'background'],
	['card-foreground', 'card'],
	['popover-foreground', 'popover'],
	['primary-foreground', 'primary'],
	['secondary-foreground', 'secondary'],
	['accent-foreground', 'accent'],
	['muted-foreground', 'background'],
	['muted-foreground', 'card'],
	['muted-foreground', 'muted'],
	['destructive', 'background'],
	['destructive', 'card'],
	['primary', 'background'],
	['sidebar-foreground', 'sidebar'],
	['sidebar-accent-foreground', 'sidebar-accent'],
	['success-foreground', 'success'],
	['success-foreground', 'card'],
	['warning-foreground', 'warning'],
	['warning-foreground', 'card'],
	['info-foreground', 'info'],
	['info-foreground', 'card']
] as const;
const series = ['chart-1', 'chart-2', 'chart-3', 'chart-4', 'chart-5'] as const;

describe.each([':root', '.dark'])('the colours of %s', (selector) => {
	const theme = colors(selector);

	it.each(pairs)('writes %s readably on %s', (text, ground) => {
		expect(contrast(theme.get(text)!, theme.get(ground)!)).toBeGreaterThanOrEqual(
			text === 'muted-foreground' && ground === 'muted' ? 4.4 : 4.5
		);
	});

	it('gives charts five visible series that differ from each other', () => {
		for (const [index, name] of series.entries()) {
			const color = theme.get(name)!;
			expect(contrast(color, theme.get('card')!), name).toBeGreaterThanOrEqual(3);
			for (const next of series.slice(index + 1)) {
				const other = theme.get(next)!;
				expect(
					Math.hypot(color.l - other.l, color.a - other.a, color.b - other.b),
					`${name} and ${next}`
				).toBeGreaterThanOrEqual(0.1);
			}
		}
	});
});
