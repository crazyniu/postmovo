import { describe, expect, it } from 'vitest';
import { eventMatchesShortcut, formatShortcut as formatIsolated } from './shortcuts.ts';

const strip = (value: string) => value.replace(/[\u2066\u2069]/g, '');
const formatShortcut = (binding: string, platform: string) =>
	strip(formatIsolated(binding, platform));

const press = (init: Partial<KeyboardEvent>) =>
	// SAFETY: the helpers read only these fields of the event.
	({
		key: '',
		code: '',
		ctrlKey: false,
		metaKey: false,
		altKey: false,
		shiftKey: false,
		repeat: false,
		isComposing: false,
		...init
	}) as KeyboardEvent;

describe('formatShortcut', () => {
	it('uses Apple glyphs in Apple modifier order on macOS', () => {
		expect(formatShortcut('mod+shift+e', 'MacIntel')).toBe('⇧⌘E');
		expect(formatShortcut('mod+alt+f', 'iPhone')).toBe('⌥⌘F');
		expect(formatShortcut('alt+c', 'MacIntel')).toBe('⌥C');
	});

	it('spells modifiers with plus signs elsewhere', () => {
		expect(formatShortcut('shift+mod+e', 'Win32')).toBe('Ctrl+Shift+E');
		expect(formatShortcut('mod+alt+f', 'Linux x86_64')).toBe('Ctrl+Alt+F');
	});

	it('renders nothing for an unbound command', () => {
		expect(formatShortcut('', 'MacIntel')).toBe('');
	});

	it('isolates shortcuts from the surrounding text direction', () => {
		expect(formatIsolated('mod+k', 'MacIntel')).toBe('\u2066⌘K\u2069');
	});
});

describe('eventMatchesShortcut', () => {
	it('reads the physical key, because ⌥F types ƒ on a Mac', () => {
		expect(
			eventMatchesShortcut(
				press({ key: 'ƒ', code: 'KeyF', metaKey: true, altKey: true }),
				'mod+alt+f'
			)
		).toBe(true);
		expect(
			eventMatchesShortcut(press({ key: 'f', ctrlKey: true, altKey: true }), 'mod+alt+f')
		).toBe(true);
	});

	it('wants exactly the named modifiers', () => {
		expect(
			eventMatchesShortcut(press({ key: 'f', code: 'KeyF', ctrlKey: true }), 'mod+alt+f')
		).toBe(false);
		expect(
			eventMatchesShortcut(
				press({ key: 'K', code: 'KeyK', ctrlKey: true, shiftKey: true }),
				'mod+k'
			)
		).toBe(false);
	});
});
