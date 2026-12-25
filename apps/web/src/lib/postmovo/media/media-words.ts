// How a file of the media library reads: its name, its kind and how it stands.
import {
	formatVideoDuration,
	isAudio,
	isImage,
	isVideo,
	type MediaItem
} from '#lib/media-presentation.ts';
import { m } from '#lib/paraglide/messages.js';

export const fileName = (media: MediaItem) =>
	media.original_filename || media.alt_text || m.media_library_title();

export function fileKind({ mime_type }: MediaItem): string {
	if (isVideo(mime_type)) return m.common_video();
	if (isAudio(mime_type)) return m.common_audio();
	if (isImage(mime_type)) return m.common_image();
	return mime_type;
}

export const pixels = ({ width, height }: MediaItem) =>
	width && height ? `${width} × ${height}` : '';

export const length = (media: MediaItem) =>
	media.duration_ms ? formatVideoDuration(media.duration_ms) : '';

export const uses = ({ usage_count: count }: MediaItem) =>
	count === 1 ? m.media_used_in_one() : count ? m.media_used_in_many({ count }) : '';

/** How far the server is with a video, in percent, or nothing when it is done. */
export function progressOf(media: MediaItem): number | null {
	const working =
		isVideo(media.mime_type) &&
		(media.processing_status === 'processing' || media.analysis_status === 'pending');
	return working ? Math.min(100, Math.max(0, media.processing_progress ?? 0)) : null;
}

/** Nothing is left of the file; a draft or a planned post still names it. */
export const isGone = (media: MediaItem) => media.analysis_status === 'deleted';

/** Why the server could not read a file, or nothing. */
export function problemOf(media: MediaItem): string {
	if (isGone(media)) return m.media_file_deleted();
	const video = isVideo(media.mime_type);
	if (media.processing_status !== 'failed' && !(video && media.analysis_status === 'failed'))
		return '';
	return video
		? media.analysis_error || m.media_video_processing_failed()
		: m.media_processing_failed();
}

/** When a file in the trash goes for good. */
export const purgeNote = (media: MediaItem, formatDate: (value: string) => string) =>
	m.media_trash_purge_date({
		date: formatDate(media.purge_after || media.trashed_at || media.created_at)
	});
