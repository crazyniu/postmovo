import { apiProblem } from '#lib/errors.ts';
import { client } from '#lib/api/client.ts';
import { m } from '#lib/paraglide/messages.js';
import type { TextCardImage, TextCardRequest } from '#lib/text-cards.ts';

// Rendering returns ephemeral image bytes for unsaved edits. Keep it in an
// imperative adapter, like editor exports, rather than caching authored state.
export async function renderTextCardPreview(
	request: TextCardRequest,
	signal: AbortSignal
): Promise<TextCardImage[]> {
	const { data, error } = await client.POST('/publications/preview-text-card', {
		body: request,
		signal
	});
	if (error || !data?.images?.length) throw apiProblem({ error });
	return data.images;
}
