import { formatVideoDuration } from '#lib/media-presentation.ts';
import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
import type { Publication } from './queue.ts';

/** Everything attached to a post and its thread, each file once. */
export function postAttachments(publication: Publication) {
	const seen = new Set<string>();
	return [
		...(publication.media ?? []),
		...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
	]
		.filter((item) => !seen.has(item.id) && seen.add(item.id))
		.map((item) => ({
			key: item.id,
			src: getAuthenticatedMediaByID(item.id),
			video: item.mime_type.startsWith('video/'),
			image: item.mime_type.startsWith('image/'),
			alt: item.alt_text ?? '',
			name: item.original_filename,
			length: item.duration_ms ? formatVideoDuration(item.duration_ms) : '',
			width: item.width,
			height: item.height
		}));
}
export type PostAttachment = ReturnType<typeof postAttachments>[number];

/** The pictures and videos among them, which open at full size. */
export const postViewables = (publication: Publication) =>
	postAttachments(publication).filter((item) => item.video || item.image);
