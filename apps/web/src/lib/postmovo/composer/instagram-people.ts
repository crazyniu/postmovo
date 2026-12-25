// People named in an Instagram post: the accounts it is shared with and the
// ones tagged on a picture or video.
import { z } from 'zod';

const storedTags = z.array(
	z.object({ username: z.string(), x: z.number().optional(), y: z.number().optional() })
);

/** "@ana" and "ana" are the same account; nothing when it cannot be a username. */
export function instagramUsername(text: string): string | undefined {
	const name = text.trim().replace(/^@/, '');
	return /^[A-Za-z0-9._]{1,30}$/.test(name) ? name : undefined;
}

function readTags(stored: string): z.infer<typeof storedTags> {
	try {
		return storedTags.parse(JSON.parse(stored || '[]'));
	} catch {
		return [];
	}
}

export const taggedNames = (stored: string): string[] =>
	readTags(stored).map(({ username }) => username);

// Instagram wants a place on the picture for each name. The first stands in the
// middle, the next above and below it, so no name covers another.
const heights = [0.5, 0.4, 0.6, 0.3, 0.7, 0.2, 0.8];

/** The stored tags for these names; a name keeps the place it had. */
export function withTaggedNames(stored: string, names: readonly string[]): string {
	if (!names.length) return '';
	const known = new Map(readTags(stored).map((tag) => [tag.username, tag]));
	return JSON.stringify(
		names.map(
			(username, index) =>
				known.get(username) ?? { username, x: 0.5, y: heights[index % heights.length] }
		)
	);
}
