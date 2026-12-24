import type { ComposerMedia } from '#lib/components/compose/media.svelte.ts';
import type { PasteMediaUploadItem } from '#lib/composer/media-queue.ts';
import { isHeicFile } from '#lib/media/heic.ts';
import { isVideoMediaFile } from '#lib/media-input.ts';
import { getAuthenticatedMediaByID } from '#lib/media-url.ts';

/** One file of a post, from the moment it is chosen. */
export interface Attachment {
	/** Stays the same when the upload ends, so its picture is not drawn again. */
	key: string;
	/** Empty while the file is still uploading. */
	mediaId: string;
	upload?: PasteMediaUploadItem;
	video: boolean;
	/** The copy on this device, when there is one. */
	local?: string;
	/** What a player or a large view opens. Empty until an iPhone photo is stored as a JPEG. */
	src: string;
}

/** The files of a post in order, stored ones first, then those on their way. */
export function attachments(
	media: Pick<ComposerMedia, 'localPreviews' | 'isVideo'>,
	mediaIds: readonly string[],
	uploads: readonly PasteMediaUploadItem[]
): Attachment[] {
	return [
		...mediaIds.map((mediaId) => {
			const local = media.localPreviews.get(mediaId);
			const src = local ?? getAuthenticatedMediaByID(mediaId);
			return { key: src, mediaId, video: media.isVideo(mediaId), local, src };
		}),
		...uploads.map((upload) => {
			const src = isHeicFile(upload.file) ? '' : upload.previewURL;
			return {
				key: upload.previewURL,
				mediaId: '',
				upload,
				video: isVideoMediaFile(upload.file),
				local: src,
				src
			};
		})
	];
}
