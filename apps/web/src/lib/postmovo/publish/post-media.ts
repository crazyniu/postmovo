import { formatVideoDuration } from '#lib/media-presentation.ts';
import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
import type { Publication } from './queue.ts';

type AttachmentMedia = NonNullable<Publication['media']>[number];

function attachments(media: readonly AttachmentMedia[]) {
	const seen = new Set<string>();
	return media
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
/** Everything attached to the shared post and its thread, each file once. */
export function postAttachments(publication: Publication) {
	return attachments([
		...(publication.media ?? []),
		...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
	]);
}
export type PostAttachment = ReturnType<typeof postAttachments>[number];

/** Pictures and videos from every account and the shared post, without duplicates. */
export const postViewables = (publication: Publication) =>
	attachments([
		...(publication.renditions ?? []).flatMap((rendition) => [
			...(rendition.segments ?? []).flatMap((segment) => [
				...(segment.output_media ?? []),
				...(segment.media ?? [])
			]),
			...(rendition.media ?? [])
		]),
		...(publication.media ?? []),
		...(publication.segments ?? []).flatMap((segment) => segment.media ?? [])
	]).filter((item) => item.video || item.image);
