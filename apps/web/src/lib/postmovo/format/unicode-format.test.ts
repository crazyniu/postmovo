import { describe, expect, it } from 'vitest';
import { formatText } from './unicode-format.ts';

describe('formatText', () => {
	it('makes letters and digits bold and toggles back', () => {
		const bold = formatText('Ship v2!', 'bold');
		expect(bold).toBe('𝗦𝗵𝗶𝗽 𝘃𝟮!');
		expect(formatText(bold, 'bold')).toBe('Ship v2!');
	});

	it('switches italic text to bold instead of removing it', () => {
		const italic = formatText('Hi', 'italic');
		expect(italic).toBe('𝘏𝘪');
		expect(formatText(italic, 'bold')).toBe('𝗛𝗶');
	});

	it('leaves letters it has no style for, like accents and CJK', () => {
		expect(formatText('Café 好', 'bold')).toBe('𝗖𝗮𝗳é 好');
	});

	it('underlines every character but line breaks and toggles back', () => {
		const underlined = formatText('ab\nc', 'underline');
		expect(underlined).toBe('a̲b̲\nc̲');
		expect(formatText(underlined, 'underline')).toBe('ab\nc');
		const both = formatText(underlined, 'strikethrough');
		expect(formatText(both, 'underline')).toBe('a̶b̶\nc̶');
	});

	it('turns lines into a list, renumbers, and removes the list again', () => {
		expect(formatText('One\n\nTwo', 'bullets')).toBe('• One\n\n• Two');
		expect(formatText('• One\n• Two', 'numbers')).toBe('1. One\n2. Two');
		expect(formatText('1. One\n2. Two', 'numbers')).toBe('One\nTwo');
	});
});
