import { getPlatformKey } from '#lib/utils.ts';

/**
 * Every Analytics chart, legend and note colours a network the same way, so
 * LinkedIn is the same colour in Visibility, Engagement, Audience and the
 * network profile. The common networks get distinct chart colours of the look;
 * the rest use a darker shade of one. Grey is kept for "Other networks".
 */
type ColorToken = `--chart-${1 | 2 | 3 | 4 | 5}` | '--destructive';

const PRIMARY = new Map<string, ColorToken>([
	['x', '--chart-1'],
	['linkedin', '--chart-3'],
	['bluesky', '--chart-2'],
	['threads', '--chart-5'],
	['instagram', '--chart-4'],
	['youtube', '--destructive']
]);

const SHADED = new Map<string, ColorToken>([
	['facebook', '--chart-3'],
	['mastodon', '--chart-2'],
	['tiktok', '--chart-1'],
	['pinterest', '--destructive'],
	['discord', '--chart-5'],
	['telegram', '--chart-4'],
	['slack', '--chart-1'],
	['googlebusiness', '--chart-5'],
	['reddit', '--destructive'],
	['pixelfed', '--chart-4'],
	['lemmy', '--chart-1'],
	['peertube', '--chart-2'],
	['piefed', '--chart-3'],
	['wordpress', '--chart-2'],
	['nostr', '--chart-5'],
	['twitch', '--chart-2'],
	['dribbble', '--chart-3']
]);

const FALLBACK_SLOTS: readonly ColorToken[] = [
	'--chart-1',
	'--chart-3',
	'--chart-2',
	'--chart-5',
	'--chart-4',
	'--destructive'
];

/** The grey shared by "Other networks" and "Other accounts". */
export const OTHER_NETWORK_COLOR = 'var(--muted-foreground)';

function shade(token: ColorToken): string {
	return `oklch(from var(${token}) calc(l - 0.16) c h)`;
}

/** The fixed chart colour for a network. */
export function networkColor(platform: string): string {
	const key = getPlatformKey(platform);
	const primary = PRIMARY.get(key);
	if (primary) return `var(${primary})`;
	const shaded = SHADED.get(key);
	if (shaded) return shade(shaded);
	let hash = 0;
	for (const character of key) hash = (hash * 31 + character.charCodeAt(0)) >>> 0;
	return shade(FALLBACK_SLOTS[hash % FALLBACK_SLOTS.length] ?? '--chart-1');
}
