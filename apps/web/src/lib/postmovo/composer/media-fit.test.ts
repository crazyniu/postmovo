import { expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { mediaMisfit } from './media-fit.ts';

const image = 'image/jpeg';
const video = 'video/mp4';
const format = (provider: string, max_count: number, mimes: string[], video_exclusive = false) => ({
	provider,
	media: { max_count, allowed_mimes: mimes, video_exclusive }
});
const catalogue = [
	format('instagram', 10, [image, video]),
	format('tiktok', 35, [image]),
	format('tiktok', 1, [video]),
	// One file of either kind.
	format('dribbble', 1, [image, video]),
	format('mastodon', 4, [image, video], true),
	format('kick', 0, []),
	format('lemmy', 1, [image])
];

it.each([
	['instagram', [image, image, video], ''],
	['tiktok', [image, video], m.postmovo_fit_no_mix()],
	['dribbble', [image, video], m.postmovo_fit_no_mix()],
	['mastodon', [image, video], m.postmovo_fit_no_mix()],
	['mastodon', [video], ''],
	['dribbble', [image, image], m.postmovo_fit_too_many({ count: 1 })],
	['kick', [image], m.postmovo_fit_text_only()],
	['lemmy', [video], m.postmovo_fit_no_video()],
	['unknown', [image], '']
])('%s with %j', (provider, mimes, misfit) => {
	expect(mediaMisfit(provider, catalogue, mimes)).toBe(misfit);
});
