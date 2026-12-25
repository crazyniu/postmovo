// PostMovo fork: the server says in English why it refused something or why a post failed. These
// are the same sentences in the reader's language, keyed by the server's text and loaded with the
// language before the app starts. A sentence without a translation stays as the server wrote it.
type Words = { exact: Map<string, string>; patterns: { match: RegExp; words: string }[] };

const files = import.meta.glob<Record<string, string>>('./server-words/*.json', {
	import: 'default'
});

let known: Words = { exact: new Map(), patterns: [] };

/**
 * Splits a word list into plain texts and texts with a value in them, "over the %d limit".
 * Those are tried in order, so the list has the more specific ones first.
 */
export function readWords(words: Record<string, string>): Words {
	const result: Words = { exact: new Map(), patterns: [] };
	for (const [text, translated] of Object.entries(words)) {
		if (!text.includes('%')) {
			result.exact.set(text, translated);
			continue;
		}
		const source = text
			.split(/%(?:\.\d+)?[dsfv]/)
			.map((part) => part.replaceAll(/[.*+?^${}()|[\]\\]/g, String.raw`\$&`))
			.join('(.+?)');
		result.patterns.push({ match: new RegExp(`^${source}$`), words: translated });
	}
	return result;
}

export function translate(text: string, words: Words): string {
	const whole = lookUp(text, words);
	if (whole) return whole;
	// What happened and what follows can be sentences of their own: "Pixelfed is
	// not available right now." and "PostMovo will try again."
	const parts = text.split(/(?<=\.) /).map((sentence) => lookUp(sentence, words));
	if (!parts.every(Boolean)) return text;
	return parts.reduce((before, part) => (/[。！？]$/.test(before) ? before : `${before} `) + part);
}

function lookUp(text: string, words: Words): string {
	const exact = words.exact.get(text);
	if (exact) return exact;
	for (const { match, words: translated } of words.patterns) {
		const values = match.exec(text)?.slice(1);
		// A value can be a word of its own, such as the "photo" in "Your photo will …".
		if (values)
			return translated.replaceAll(/\$(\d)/g, (_, index: string) => {
				const value = values[Number(index) - 1] ?? '';
				return words.exact.get(value) ?? value;
			});
	}
	return '';
}

/** Call before anything renders: a sentence shown earlier is English. */
export async function loadServerWords(locale: string): Promise<void> {
	const load = files[`./server-words/${locale}.json`];
	if (load) known = readWords(await load());
}

// Behind this sentence the server lists every problem in English. The post itself
// shows them in the reader's language, where they can be mended.
const BLOCKED =
	'This post has errors that block publishing. Fix the issues listed on the post, then try again.';

/** Why the server refused something or a post failed, in the reader's language. */
export function serverWords(text: string): string {
	const blocked = text.startsWith(BLOCKED) && known.exact.get(BLOCKED);
	return blocked || translate(text, known);
}
