import type { VideoMetadata } from './types';
import { formatBytes as formatByteSize } from '../byte-size';

/** The largest video an upload may hold. */
export const MAX_VIDEO_UPLOAD_BYTES = 5 * 1024 * 1024 * 1024;

export function isCanonicalPlatformVideo(metadata: VideoMetadata): boolean {
	return (
		metadata.mimeType === 'video/mp4' &&
		metadata.videoCodec === 'avc' &&
		(metadata.audioCodec === null || metadata.audioCodec === 'aac')
	);
}

/**
 * Binary-base (1024) byte display for video constraint messages.
 * Delegates to the shared byte-size owner (issue #376). Non-finite input
 * returns `undefined`; the caller supplies the limit message instead of the
 * formatter embedding English copy.
 */
export function formatBytes(
	bytes: number,
	opts?: { locale?: string; maximumFractionDigits?: number }
): string | undefined {
	return formatByteSize(bytes, { ...opts, base: 'iec' });
}
