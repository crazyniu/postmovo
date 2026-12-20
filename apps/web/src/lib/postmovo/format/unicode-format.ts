// PostMovo fork: text formatting for networks without rich text. Bold and
// italic use Unicode's sans-serif mathematical letters, underline and
// strikethrough combining marks, lists plain prefixes. Applying a format the
// whole selection already has removes it.

export type TextFormat = 'bold' | 'italic' | 'underline' | 'strikethrough' | 'bullets' | 'numbers';

interface LetterStyle {
	upper: number;
	lower: number;
	digit?: number;
}

const letterStyles = {
	bold: { upper: 0x1d5d4, lower: 0x1d5ee, digit: 0x1d7ec },
	italic: { upper: 0x1d608, lower: 0x1d622 }
} satisfies Record<'bold' | 'italic', LetterStyle>;

const marks = { underline: '̲', strikethrough: '̶' };

// Styled letter → [plain letter, style].
const styledLetters = new Map<string, [string, keyof typeof letterStyles]>();
for (const name of ['bold', 'italic'] as const) {
	const style: LetterStyle = letterStyles[name];
	for (let index = 0; index < 26; index++) {
		styledLetters.set(String.fromCodePoint(style.upper + index), [
			String.fromCharCode(65 + index),
			name
		]);
		styledLetters.set(String.fromCodePoint(style.lower + index), [
			String.fromCharCode(97 + index),
			name
		]);
	}
	if (style.digit !== undefined) {
		for (let index = 0; index < 10; index++) {
			styledLetters.set(String.fromCodePoint(style.digit + index), [
				String.fromCharCode(48 + index),
				name
			]);
		}
	}
}

function styleLetter(char: string, style: LetterStyle): string {
	const code = char.charCodeAt(0);
	if (char.length !== 1) return char;
	if (code >= 65 && code <= 90) return String.fromCodePoint(style.upper + code - 65);
	if (code >= 97 && code <= 122) return String.fromCodePoint(style.lower + code - 97);
	if (code >= 48 && code <= 57 && style.digit !== undefined)
		return String.fromCodePoint(style.digit + code - 48);
	return char;
}

function plainLetters(text: string): string {
	return Array.from(text, (char) => styledLetters.get(char)?.[0] ?? char).join('');
}

function hasLetterStyle(text: string, name: keyof typeof letterStyles): boolean {
	let styled = 0;
	for (const char of text) {
		const entry = styledLetters.get(char);
		if (entry) {
			if (entry[1] !== name) return false;
			styled++;
		} else if (/[A-Za-z]/.test(char)) return false;
	}
	return styled > 0;
}

const markSet = new Set(Object.values(marks));

// Every character but line breaks carries the mark, among the marks after it.
function hasMark(text: string, mark: string): boolean {
	const chars = Array.from(text);
	let letters = 0;
	for (let index = 0; index < chars.length; index++) {
		const char = chars[index]!;
		if (char === '\n' || markSet.has(char)) continue;
		letters++;
		let next = index + 1;
		let found = false;
		while (next < chars.length && markSet.has(chars[next]!)) {
			if (chars[next] === mark) found = true;
			next++;
		}
		if (!found) return false;
	}
	return letters > 0;
}

function withoutMark(text: string, mark: string): string {
	return text.split(mark).join('');
}

function withMark(text: string, mark: string): string {
	return Array.from(withoutMark(text, mark), (char) =>
		char === '\n' || markSet.has(char) ? char : char + mark
	).join('');
}

const bullet = '• ';
const numbered = /^\d+\.\s/;

function listLines(text: string, format: 'bullets' | 'numbers'): string {
	const lines = text.split('\n');
	const filled = lines.filter((line) => line.trim());
	const isList =
		filled.length > 0 &&
		filled.every((line) => (format === 'bullets' ? line.startsWith(bullet) : numbered.test(line)));
	let number = 0;
	return lines
		.map((line) => {
			if (!line.trim()) return line;
			const bare = line.startsWith(bullet) ? line.slice(bullet.length) : line.replace(numbered, '');
			if (isList) return bare;
			number++;
			return format === 'bullets' ? `${bullet}${bare}` : `${number}. ${bare}`;
		})
		.join('\n');
}

export function formatText(text: string, format: TextFormat): string {
	switch (format) {
		case 'bold':
		case 'italic': {
			const plain = plainLetters(text);
			if (hasLetterStyle(text, format)) return plain;
			const style = letterStyles[format];
			return Array.from(plain, (char) => styleLetter(char, style)).join('');
		}
		case 'underline':
		case 'strikethrough': {
			const mark = marks[format];
			return hasMark(text, mark) ? withoutMark(text, mark) : withMark(text, mark);
		}
		case 'bullets':
		case 'numbers':
			return listLines(text, format);
	}
}
