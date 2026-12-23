// PostMovo fork: fitting text into the PDF report. Chinese, Japanese and Thai
// write without spaces and links are one long word, so a word that is wider
// than the line breaks between characters.

const graphemes = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

function characters(value: string) {
	return Array.from(graphemes.segment(value), (part) => part.segment);
}

/** Shortens a text to `width` and marks the cut with an ellipsis. */
export function fitText(measure: (value: string) => number, value: string, width: number) {
	if (measure(value) <= width) return value;
	const parts = characters(value);
	while (parts.length && measure(`${parts.join('')}…`) > width) parts.pop();
	return `${parts.join('')}…`;
}

/** Wraps a text into at most `lines` lines of `width`. */
export function wrapText(
	measure: (value: string) => number,
	value: string,
	width: number,
	lines: number
) {
	const out: string[] = [];
	let current = '';
	for (const word of value.replace(/\s+/g, ' ').trim().split(' ')) {
		const next = current ? `${current} ${word}` : word;
		if (measure(next) <= width) {
			current = next;
		} else if (measure(word) <= width) {
			out.push(current);
			current = word;
		} else {
			if (current) current += ' ';
			for (const character of characters(word)) {
				if (current.trim() && measure(current + character) > width) {
					out.push(current.trimEnd());
					current = '';
				}
				current += character;
			}
		}
		if (out.length >= lines) break;
	}
	if (out.length < lines) return current ? [...out, current] : out;
	const kept = out.slice(0, lines);
	kept[lines - 1] = fitText(measure, `${kept[lines - 1]}…`, width);
	return kept;
}
