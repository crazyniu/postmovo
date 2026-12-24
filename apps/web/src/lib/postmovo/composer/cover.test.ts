import { expect, it } from 'vitest';
import type { components } from '#lib/api/types.js';
import { coverOf, coverSettings, coverValues } from './cover.ts';

type Setting = components['schemas']['SettingDefinition'];

// SAFETY: the cover reads only a setting's key, conditions and availability.
const setting = (key: string, more: Partial<Setting> = {}) => ({ key, ...more }) as Setting;

it('finds how a channel takes a cover, and only when it takes one now', () => {
	const instagram = [
		setting('title'),
		setting('cover_media_id'),
		setting('thumbnail_timestamp_ms')
	];
	expect(coverSettings(instagram, {}, 'instagram.reel')).toEqual({
		picture: 'cover_media_id',
		frame: 'thumbnail_timestamp_ms'
	});
	expect(
		coverSettings(
			[setting('thumbnail_media_id', { unavailable_reason: 'Facebook picks it.' })],
			{},
			'facebook.reel'
		)
	).toBeNull();
	expect(coverSettings([setting('thumbnail_media_id')], {}, 'youtube.short')).toBeNull();

	const tiktok = [
		setting('cover_timestamp_ms', {
			dependencies: [{ key: 'content_posting_method', operator: 'equals', value: 'DIRECT_POST' }]
		})
	];
	expect(coverSettings(tiktok, { content_posting_method: 'UPLOAD' }, 'tiktok.video')).toBeNull();
	expect(coverSettings(tiktok, { content_posting_method: 'DIRECT_POST' }, 'tiktok.video')).toEqual({
		picture: undefined,
		frame: 'cover_timestamp_ms'
	});
});

it('stores a moment where a channel takes one and its picture everywhere else', () => {
	const moment = { timestampMs: 4000, pictureId: 'frame' };
	const both = { picture: 'cover_media_id', frame: 'thumbnail_timestamp_ms' } as const;
	const pictureOnly = { picture: 'thumbnail_media_id' } as const;

	expect(coverValues(both, moment)).toEqual({ cover_media_id: '', thumbnail_timestamp_ms: 4000 });
	expect(coverValues(pictureOnly, moment)).toEqual({ thumbnail_media_id: 'frame' });
	expect(coverValues(both, { pictureId: 'own' })).toEqual({
		cover_media_id: 'own',
		thumbnail_timestamp_ms: ''
	});
	expect(coverValues(both, null)).toEqual({ cover_media_id: '', thumbnail_timestamp_ms: '' });

	expect(coverOf(both, coverValues(both, moment))).toEqual({ timestampMs: 4000 });
	expect(coverOf(both, { thumbnail_timestamp_ms: 0 })).toEqual({ timestampMs: 0 });
	expect(coverOf(both, coverValues(both, null))).toBeNull();
});
