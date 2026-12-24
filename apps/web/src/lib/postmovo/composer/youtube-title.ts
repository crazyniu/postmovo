const TITLE_MAX_CHARACTERS = 100;

/**
 * The title a video gets when its author leaves the title empty, as the server
 * writes it (`providerlimits.YouTubeTitleFromText`): the first line of the text,
 * without the characters YouTube refuses and cut between words at its limit.
 */
export function youtubeTitle(text: string): string {
	for (const source of text.split('\n')) {
		const line = source.replace(/[<>]/g, '').trim().replace(/\s+/g, ' ');
		if (!line) continue;
		const characters = [...line];
		if (characters.length <= TITLE_MAX_CHARACTERS) return line;
		const space = characters.lastIndexOf(' ', TITLE_MAX_CHARACTERS);
		return characters.slice(0, space > 0 ? space : TITLE_MAX_CHARACTERS).join('');
	}
	return '';
}
