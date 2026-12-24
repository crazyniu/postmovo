/** A text cut into words with what follows them, also in languages that write no spaces. */
export function words(text: string, locale: string): string[] {
	if (!('Segmenter' in Intl)) return text.split(/(?<=\s)/u);
	const parts: string[] = [];
	for (const { segment, isWordLike } of new Intl.Segmenter(locale, {
		granularity: 'word'
	}).segment(text)) {
		if (isWordLike || parts.length === 0) parts.push(segment);
		else parts[parts.length - 1] += segment;
	}
	return parts;
}
