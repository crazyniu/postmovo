import { convert } from '@asamuzakjp/css-color';
import type { LOOK } from '@openpost/ui/themes/look/index.js';

type Colors = (typeof LOOK)['light']['colors'];
type Token = keyof Colors;
type Rgba = { red: number; green: number; blue: number; alpha: number };

const TEXT = 4.5;
const FOCUS = 3;
/** Smallest OKLab distances at which two actions, or two status colours, read as different. */
const ACTION_DISTANCE = 0.014;
const STATUS_DISTANCE = 0.04;

const ACTIONS = ['Focal', 'Primary', 'Ordinary', 'Quiet', 'Destructive'] as const;

/** Text colour, the colour behind it, and what shows through a translucent background. */
const TEXT_PAIRS: readonly (readonly [Token, Token, Token])[] = [
	['ink', 'canvas', 'canvas'],
	['mutedInk', 'canvas', 'canvas'],
	['ink', 'surface', 'canvas'],
	['ink', 'surfaceRaised', 'canvas'],
	['ink', 'surfaceSunken', 'canvas'],
	['selectionInk', 'selection', 'canvas'],
	['brandInk', 'brand', 'canvas'],
	['workspaceInk', 'workspace', 'canvas'],
	['dangerInk', 'danger', 'canvas'],
	['successInk', 'success', 'canvas'],
	['warningInk', 'warning', 'canvas'],
	['infoInk', 'info', 'canvas'],
	['fieldInk', 'field', 'canvas'],
	['fieldInk', 'fieldHover', 'canvas'],
	['fieldInk', 'fieldFocus', 'canvas'],
	['fieldDisabledInk', 'fieldDisabled', 'canvas'],
	['disabledInk', 'disabled', 'canvas'],
	['navigationActiveInk', 'navigationActive', 'canvas'],
	['sidebarInk', 'sidebar', 'canvas'],
	['sidebarActiveInk', 'sidebarActive', 'sidebar'],
	['chromeInk', 'chrome', 'canvas'],
	...(['canvas', 'surface'] as const).flatMap((underlay) => [
		['actionLink', underlay, underlay] as const,
		['actionLinkHover', underlay, underlay] as const,
		...ACTIONS.flatMap((action) =>
			(['', 'Hover', 'Active'] as const).map(
				(state) => [`action${action}Ink`, `action${action}${state}`, underlay] as const
			)
		)
	])
];

function rgba(value: string): Rgba {
	const [red = NaN, green = NaN, blue = NaN, alpha = NaN] = convert.colorToRgb(value).map(Number);
	const color = { red: red / 255, green: green / 255, blue: blue / 255, alpha };
	if (Object.values(color).some(Number.isNaN)) throw new Error(`Not a CSS color: ${value}`);
	return color;
}

function over(top: Rgba, bottom: Rgba): Rgba {
	const alpha = top.alpha + bottom.alpha * (1 - top.alpha);
	const mix = (channel: 'red' | 'green' | 'blue') =>
		(top[channel] * top.alpha + bottom[channel] * bottom.alpha * (1 - top.alpha)) / alpha;
	return { red: mix('red'), green: mix('green'), blue: mix('blue'), alpha };
}

const linear = (channel: number) =>
	channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;

const luminance = (color: Rgba) =>
	0.2126 * linear(color.red) + 0.7152 * linear(color.green) + 0.0722 * linear(color.blue);

/** WCAG contrast of `foreground` on `background`, which may let `underlay` through. */
export function colorContrast(foreground: string, background: string, underlay = 'white'): number {
	const behind = over(rgba(background), over(rgba(underlay), rgba('white')));
	const [light = 0, dark = 0] = [luminance(over(rgba(foreground), behind)), luminance(behind)].sort(
		(first, second) => second - first
	);
	return (light + 0.05) / (dark + 0.05);
}

function oklab(color: Rgba) {
	const [red, green, blue] = [linear(color.red), linear(color.green), linear(color.blue)];
	const l = Math.cbrt(0.4122214708 * red + 0.5363325363 * green + 0.0514459929 * blue);
	const m = Math.cbrt(0.2119034982 * red + 0.6806995451 * green + 0.1073969566 * blue);
	const s = Math.cbrt(0.0883024619 * red + 0.2817188376 * green + 0.6299787005 * blue);
	return [
		0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
		1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
		0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s
	] as const;
}

/** Everything in a scheme that is too hard to read or to tell apart; empty when the colours pass. */
export function colorProblems(colors: Colors): string[] {
	const problems: string[] = [];
	const contrast = (foreground: Token, background: Token, underlay: Token, minimum: number) => {
		const ratio = colorContrast(colors[foreground], colors[background], colors[underlay]);
		if (ratio < minimum) problems.push(`${foreground} on ${background}: ${ratio.toFixed(2)}`);
	};
	const distance = (first: Token, second: Token) => {
		const [a, b] = [first, second].map((token) =>
			oklab(over(rgba(colors[token]), rgba(colors.canvas)))
		);
		return Math.hypot(a![0] - b![0], a![1] - b![1], a![2] - b![2]);
	};
	const distinct = (first: Token, second: Token, minimum: number) => {
		if (distance(first, second) < minimum) problems.push(`${first} looks like ${second}`);
	};

	for (const [foreground, background, underlay] of TEXT_PAIRS)
		contrast(foreground, background, underlay, TEXT);
	for (const background of ['canvas', 'surface', 'field', 'sidebar', 'actionOrdinary'] as const)
		contrast('focus', background, 'canvas', FOCUS);
	for (const state of ['', 'Hover', 'Active'] as const)
		distinct('focus', `actionFocal${state}`, ACTION_DISTANCE);
	for (const action of ACTIONS) {
		distinct(`action${action}`, `action${action}Hover`, ACTION_DISTANCE);
		distinct(`action${action}`, `action${action}Active`, ACTION_DISTANCE);
		distinct(`action${action}Hover`, `action${action}Active`, ACTION_DISTANCE);
		if (
			action !== 'Destructive' &&
			distance('actionDestructive', `action${action}`) < ACTION_DISTANCE &&
			distance('actionDestructiveInk', `action${action}Ink`) < ACTION_DISTANCE
		)
			problems.push(`actionDestructive looks like action${action}`);
	}
	const statuses = ['danger', 'success', 'warning', 'info'] as const;
	for (const [index, status] of statuses.entries())
		for (const other of statuses.slice(index + 1)) distinct(status, other, STATUS_DISTANCE);
	return problems;
}
