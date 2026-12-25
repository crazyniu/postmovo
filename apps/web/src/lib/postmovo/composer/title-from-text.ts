// What YouTube and Pinterest take.
const TITLE_MAX_CHARACTERS = 100;

/**
 * The title a post gets when its author leaves the title empty, as the server
 * writes it (`providerlimits.TitleFromText`): the first line of the text, cut
 * between words at the network's limit, without a comma or dash before the cut.
 */
export function titleFromText(text: string): string {
	for (const source of text.split('\n')) {
		const line = source.trim().replace(/\s+/g, ' ');
		if (!line) continue;
		const characters = [...line];
		if (characters.length <= TITLE_MAX_CHARACTERS) return line;
		const space = characters.lastIndexOf(' ', TITLE_MAX_CHARACTERS);
		if (space <= 0) return characters.slice(0, TITLE_MAX_CHARACTERS).join('');
		const words = characters.slice(0, space).join('');
		return words.replace(/[ ,;:(–—-]+$/u, '') || words;
	}
	return '';
}

/** The same without the characters YouTube refuses. */
export function youtubeTitle(text: string): string {
	return titleFromText(text.replace(/[<>]/g, ''));
}
