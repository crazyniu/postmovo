import { expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { keptChoice, metaFormatChoices, type MetaNetwork, type PostFile } from './meta-formats.ts';

const image: PostFile = { mimeType: 'image/jpeg' };
const video: PostFile = { mimeType: 'video/mp4', durationMs: 20_000 };
const long: PostFile = { mimeType: 'video/mp4', durationMs: 75_000 };
const catalogue = [
	{ output_profile: 'instagram.story', media: { max_duration_seconds: 60 } },
	{ output_profile: 'instagram.reel', media: { max_duration_seconds: 900 } }
];

const open = (network: MetaNetwork, files: PostFile[]) =>
	metaFormatChoices(network, files, catalogue)
		.filter(({ disabled }) => !disabled)
		.map(({ value }) => value);

it.each<[MetaNetwork, PostFile[], string[]]>([
	['instagram', [], ['instagram.feed', 'instagram.story', 'instagram.reel']],
	['instagram', [image], ['instagram.feed', 'instagram.story']],
	['instagram', [image, video], ['instagram.carousel']],
	['instagram', [video], ['instagram.story', 'instagram.reel']],
	['instagram', [long], ['instagram.reel']],
	['facebook', [], ['facebook.post', 'facebook.story', 'facebook.reel']],
	['facebook', [image], ['facebook.photo', 'facebook.story']],
	['facebook', [image, image], ['facebook.carousel']],
	['facebook', [video], ['facebook.video', 'facebook.story', 'facebook.reel']]
])('%s offers for %j', (network, files, offered) => {
	expect(open(network, files)).toEqual(offered);
});

it('keeps three choices in one order and says what Feed holds and why others are closed', () => {
	const choices = metaFormatChoices('instagram', [image, image], catalogue);
	expect(choices.map(({ label }) => label)).toEqual([
		m.postmovo_format_feed(),
		m.postmovo_format_story(),
		m.postmovo_format_reel()
	]);
	expect(choices[0].detail).toBe(m.postmovo_format_photos({ count: 2 }));
	expect(choices[1].reason).toBe(m.postmovo_format_story_one());
	expect(choices[2].reason).toBe(m.postmovo_format_reel_one_video());
});

it.each<[MetaNetwork, string, PostFile[], string]>([
	['instagram', 'instagram.feed', [image, image], 'instagram.carousel'],
	['instagram', 'instagram.carousel', [image], 'instagram.feed'],
	// One video alone is a Reel on Instagram, so the usual format counts again.
	['instagram', 'instagram.feed', [video], ''],
	['instagram', 'instagram.reel', [], 'instagram.reel'],
	['instagram', 'instagram.reel', [image], ''],
	['instagram', 'instagram.story', [image, image], 'instagram.story'],
	['facebook', 'facebook.post', [video], 'facebook.video'],
	['facebook', 'facebook.carousel', [], 'facebook.post'],
	['facebook', 'facebook.carousel', [{ mimeType: '' }], 'facebook.carousel']
])('%s: %s with %j becomes "%s"', (network, chosen, files, kept) => {
	expect(keptChoice(network, chosen, files)).toBe(kept);
});
