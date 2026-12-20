// PostMovo fork: the composer's channel search. A channel matches when its
// name and network together contain every word, ignoring case.
import { searchWords } from '../publish/post-search.ts';

export function matchingChannels<T>(
	channels: readonly T[],
	query: string,
	fields: (channel: T) => readonly string[]
): T[] {
	const words = searchWords(query);
	if (!words.length) return [...channels];
	return channels.filter((channel) => {
		const text = fields(channel).join(' ').toLocaleLowerCase();
		return words.every((word) => text.includes(word));
	});
}
