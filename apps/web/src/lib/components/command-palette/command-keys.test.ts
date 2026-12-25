import { expect, it } from 'vitest';
import { KeySequence, pressedKey } from './command-keys.ts';

const typed = (keys: string, gap = 200) => {
	const sequence = new KeySequence();
	return [...keys].map((key, index) => sequence.press(key, 10_000 + index * gap));
};

it('names the command two keys spell, and starts over after it', () => {
	expect(typed('gh')).toEqual([undefined, 'nav:home']);
	expect(typed('ghh')).toEqual([undefined, 'nav:home', undefined]);
	expect(typed('xgp')).toEqual([undefined, undefined, 'nav:posts']);
	expect(typed('?')).toEqual(['help:shortcuts']);
});

it('forgets the first key when the second comes late', () => {
	expect(typed('gh', 5_000)).toEqual([undefined, undefined]);
});

it('reads the key itself where the keyboard writes another script', () => {
	expect(pressedKey({ key: 'ا', code: 'KeyH' })).toBe('h');
	expect(pressedKey({ key: '?', code: 'Slash' })).toBe('?');
	// On a keyboard with another layout the letter counts, not its place.
	expect(pressedKey({ key: 'h', code: 'KeyJ' })).toBe('h');
});
