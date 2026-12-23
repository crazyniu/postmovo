import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';
import { PLATFORM_LIMITS } from '../../../../../packages/platform-text/src/index';
import { channelLimits, videoLimit } from './channel-limits';
import { channelList } from './site';

const repo = (path: string) =>
	readFileSync(new URL(`../../../../../${path}`, import.meta.url), 'utf8');

// The media guide is generated from the server's capability catalogue: one row per format.
const cell = (value: string | undefined) => (value && value !== '-' ? Number(value) : undefined);
const formats = repo('apps/docs/content/docs/guides/media-limits.mdx')
	.split('\n')
	.filter((line) => line.startsWith('|') && !line.includes('via Zernio'))
	.map((line) =>
		line
			.split('|')
			.slice(1, -1)
			.map((part) => part.trim())
	)
	.filter((cells) => /^\d+–\d+$/.test(cells[1] ?? ''))
	.map(([format = '', attachments = '', types = '', bytes, , seconds]) => ({
		format,
		most: Number(attachments.split('–')[1]),
		images: types.includes('image/'),
		video: types.includes('video/'),
		types: types.split(', '),
		bytes: cell(bytes),
		seconds: cell(seconds)
	}));

// How the guide names a channel where it differs from the site.
const guideNames = new Map([
	['googlebusiness', 'Google Business'],
	['devto', 'DEV']
]);

const fileNames = new Map([
	['image/jpeg', 'JPEG'],
	['image/png', 'PNG'],
	['image/webp', 'WebP'],
	['image/gif', 'GIF'],
	['video/mp4', 'MP4'],
	['video/quicktime', 'MOV'],
	['video/webm', 'WebM'],
	['video/x-matroska', 'MKV']
]);

describe('channel limits', () => {
	test('every channel has its limits, with the text length PostMovo counts against', () => {
		expect([...channelLimits.keys()].sort()).toEqual(channelList.map(({ slug }) => slug).sort());
		const texts = new Map(Object.values(PLATFORM_LIMITS).map((own) => [String(own.key), own]));
		for (const [slug, limits] of channelLimits) {
			expect(limits.text, slug).toBe(texts.get(slug)?.charLimit);
		}
	});

	test('images and video follow the media guide', () => {
		expect(formats.length).toBeGreaterThan(40);
		for (const { slug, name } of channelList) {
			const rows = formats.filter((row) =>
				row.format.startsWith(`${guideNames.get(slug) ?? name} `)
			);
			const limits = channelLimits.get(slug);
			const most = Math.max(0, ...rows.filter((row) => row.images).map((row) => row.most));
			expect(limits?.images?.most ?? 0, `${slug} images`).toBe(most);

			// The files any of the channel's formats takes, in the order of `fileNames`.
			const files = (kind: string) =>
				[...fileNames]
					.filter(([type]) => type.startsWith(kind) && rows.some((row) => row.types.includes(type)))
					.map(([, name]) => name)
					.join(', ');
			expect(limits?.images?.files ?? '', `${slug} image files`).toBe(files('image/'));
			expect(limits?.video?.files ?? '', `${slug} video files`).toBe(files('video/'));

			const videos = rows.filter((row) => row.video);
			expect(limits?.video !== undefined, `${slug} video`).toBe(videos.length > 0);
			const seconds = Math.max(0, ...videos.map((row) => row.seconds ?? 0));
			expect((limits?.video?.minutes ?? 0) * 60, `${slug} video length`).toBe(seconds);
			// A network counts a megabyte as 1,000,000 or as 1,048,576 bytes.
			const bytes = Math.max(0, ...videos.map((row) => row.bytes ?? 0));
			const megabytes = limits?.video?.megabytes ?? 0;
			expect([megabytes * 1_000_000, megabytes * 1_048_576], `${slug} video size`).toContain(bytes);
		}
	});

	test('a channel deletes sent posts where the server can', () => {
		const source = repo('apps/server/internal/platform/postmovo_post_delete.go');
		const scopes = /var postDeleteScopes = [^\n]*\n([\s\S]*?)\n}/.exec(source)?.[1] ?? '';
		const server = [...scopes.matchAll(/^\tprovider(\w+):/gm)].map((match) =>
			(match[1] ?? '').toLowerCase()
		);
		expect(server.length).toBeGreaterThan(5);
		const site = [...channelLimits].flatMap(([slug, { deletes }]) => (deletes ? [slug] : []));
		expect(site.sort()).toEqual(server.sort());
	});

	test('video limits read in the units of the language', () => {
		expect(videoLimit({ minutes: 720, megabytes: 2048 }, 'en')).toBe('12 hr · 2 GB');
		expect(videoLimit({ minutes: 10, megabytes: 300 }, 'de')).toBe('10 Min. · 300 MB');
		expect(videoLimit({}, 'en')).toBe('');
	});
});
