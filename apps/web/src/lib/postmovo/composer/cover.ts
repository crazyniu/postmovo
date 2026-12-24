import type { components } from '#lib/api/types.js';
import type { ComposerSettings } from '#lib/components/compose/modes.ts';
import { conditionsMet } from '#lib/components/compose/setting-rules.ts';

type SettingDefinition = components['schemas']['SettingDefinition'];

export const pictureKeys = ['cover_media_id', 'thumbnail_media_id'] as const;
export const frameKeys = ['cover_timestamp_ms', 'thumbnail_timestamp_ms'] as const;

/** Every setting the cover dialog owns, so forms leave them out. */
export const coverSettingKeys: ReadonlySet<string> = new Set([...pictureKeys, ...frameKeys]);

/** Where one channel keeps its cover: as a picture, as a moment of the video, or either. */
export interface CoverSettings {
	picture?: (typeof pictureKeys)[number];
	frame?: (typeof frameKeys)[number];
}

/**
 * A chosen cover. A moment of the video may come with its picture, for the
 * networks that only take a picture.
 */
export interface Cover {
	timestampMs?: number;
	pictureId?: string;
}

/** How a channel takes a cover now, or null when it takes none. */
export function coverSettings(
	settings: readonly SettingDefinition[],
	values: ComposerSettings,
	outputProfile: string
): CoverSettings | null {
	// YouTube picks a Short's thumbnail itself and ignores a picture sent with it.
	if (outputProfile === 'youtube.short') return null;
	const usable = (key: string) =>
		settings.some(
			(setting) =>
				setting.key === key &&
				!setting.unavailable_reason &&
				conditionsMet(setting.dependencies, values)
		);
	const picture = pictureKeys.find(usable);
	const frame = frameKeys.find(usable);
	return picture || frame ? { picture, frame } : null;
}

/** The cover a channel's settings hold. A picture wins, as it does on the networks. */
export function coverOf(keys: CoverSettings, values: ComposerSettings): Cover | null {
	const picture = keys.picture ? String(values[keys.picture] ?? '').trim() : '';
	if (picture) return { pictureId: picture };
	const frame = keys.frame ? String(values[keys.frame] ?? '').trim() : '';
	return frame && Number.isFinite(Number(frame)) ? { timestampMs: Number(frame) } : null;
}

/** What to store so a channel shows this cover, or its own choice when there is none. */
export function coverValues(keys: CoverSettings, cover: Cover | null): ComposerSettings {
	const values: ComposerSettings = {};
	if (keys.picture) values[keys.picture] = '';
	if (keys.frame) values[keys.frame] = '';
	if (keys.frame && cover?.timestampMs !== undefined) values[keys.frame] = cover.timestampMs;
	else if (keys.picture && cover?.pictureId) values[keys.picture] = cover.pictureId;
	return values;
}
