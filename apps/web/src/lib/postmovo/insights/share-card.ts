import { apiProblem } from '#lib/errors.ts';
import { client } from '#lib/api/client.ts';
import { m } from '#lib/paraglide/messages.js';
import type { TextCardImage } from '#lib/text-cards.ts';

export const shareFormats = ['square', 'portrait', 'story'] as const;
export type ShareFormat = (typeof shareFormats)[number];

// The Insights share image: the summary drawn with one channel's name and
// photo. Ephemeral bytes, so an imperative call rather than a cached query.
export async function renderShareCard(
	socialAccountId: string,
	text: string,
	format: ShareFormat,
	signal: AbortSignal
): Promise<TextCardImage> {
	const { data, error } = await client.POST('/insights/share-card', {
		body: { social_account_id: socialAccountId, text, format },
		signal
	});
	if (error || !data) throw apiProblem({ error });
	return data;
}
