// PostMovo fork: what a Publish card says about a destination's own settings,
// as Buffer's chips: a YouTube video's format and privacy, and whether a
// first comment follows it.
import type { Rendition } from './queue.ts';

export type VideoFormat = 'short' | 'video';
export type Privacy = 'public' | 'unlisted' | 'private';

type DetailRendition = Pick<Rendition, 'platform' | 'profile' | 'output_profile' | 'settings'>;

// A YouTube destination's format, or null for other networks and for posts
// without a video.
export function videoFormat(rendition: DetailRendition, hasVideo: boolean): VideoFormat | null {
	if (rendition.platform !== 'youtube') return null;
	if (rendition.profile === 'short_video' || rendition.output_profile === 'youtube.short') {
		return 'short';
	}
	return hasVideo ? 'video' : null;
}

/** One of a destination's own settings, when it is written text. */
export function writtenSetting(rendition: Pick<Rendition, 'settings'>, key: string): string {
	const value = rendition.settings?.[key];
	// oxlint-disable-next-line anti-slop/no-runtime-typeof -- Destination settings are untyped provider JSON; this reads one string field from it.
	return typeof value === 'string' ? value.trim() : '';
}

export function videoPrivacy(rendition: DetailRendition): Privacy | null {
	const value = writtenSetting(rendition, 'privacy');
	return value === 'public' || value === 'unlisted' || value === 'private' ? value : null;
}

export function hasFirstComment(rendition: DetailRendition): boolean {
	return writtenSetting(rendition, 'first_comment') !== '';
}
