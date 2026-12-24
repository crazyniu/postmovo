import { apiProblem } from '#lib/errors.ts';
import type { components } from '#lib/api/types.js';
import { client } from '#lib/api/client.ts';
import type { MediaUploadResult } from '#lib/media-upload-client.ts';
import { m } from '#lib/paraglide/messages.js';

/** Bluesky's limit, the smallest of any network: a PNG below it fits everywhere as it is. */
const SMALLEST_IMAGE_LIMIT_BYTES = 2_000_000;

/** Whether a smaller copy of a new image can spare a network its own version. */
export function worthOptimizing(mimeType: string | undefined, bytes: number | undefined): boolean {
	return mimeType === 'image/png' && (bytes ?? 0) > SMALLEST_IMAGE_LIMIT_BYTES;
}

export async function optimizeStoredImage(
	mediaId: string,
	signal?: AbortSignal
): Promise<MediaUploadResult | null> {
	const { data, error } = await client.POST('/media/{id}/optimize-image', {
		params: { path: { id: mediaId } },
		signal
	});
	if (error || !data) throw apiProblem({ error });
	return data.optimized ? data.media : null;
}

export async function fitStoredImage(options: {
	mediaId: string;
	accountId: string;
	outputProfile: string;
	settings: NonNullable<components['schemas']['PrepareMediaImageBody']['settings']>;
	altText: string;
	signal: AbortSignal;
}): Promise<MediaUploadResult> {
	const { data, error } = await client.POST('/media/{id}/prepare-image', {
		params: { path: { id: options.mediaId } },
		body: {
			account_id: options.accountId,
			output_profile: options.outputProfile,
			settings: options.settings,
			alt_text: options.altText
		},
		signal: options.signal
	});
	if (error || !data) throw apiProblem({ error });
	return data.media;
}
