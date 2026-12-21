import { describe, expect, it } from 'vitest';
import { formatShortcut as formatIsolated, shortcutBinding } from './shortcuts';

const strip = (value: string) => value.replace(/[\u2066\u2069]/g, '');
const formatShortcut = (binding: string, platform: string) =>
	strip(formatIsolated(binding, platform));

describe('formatShortcut', () => {
	it('uses Apple glyphs in Apple modifier order on macOS', () => {
		expect(formatShortcut('mod+shift+e', 'MacIntel')).toBe('⇧⌘E');
		expect(formatShortcut('shift+mod+z', 'MacIntel')).toBe('⇧⌘Z');
		expect(formatShortcut('alt+c', 'MacIntel')).toBe('⌥C');
		expect(formatShortcut('mod+comma', 'MacIntel')).toBe('⌘,');
		expect(formatShortcut('backspace', 'iPhone')).toBe('⌫');
		expect(formatShortcut('mod+enter', 'MacIntel')).toBe('⌘↩');
	});

	it('spells modifiers with plus signs elsewhere', () => {
		expect(formatShortcut('mod+shift+e', 'Win32')).toBe('Ctrl+Shift+E');
		expect(formatShortcut('alt+c', 'Linux x86_64')).toBe('Alt+C');
		expect(formatShortcut('backspace', 'Win32')).toBe('Backspace');
		expect(formatShortcut('mod+k', 'Win32')).toBe('Ctrl+K');
	});

	it('renders nothing for an unbound command', () => {
		expect(formatShortcut('', 'MacIntel')).toBe('');
	});
});

it('isolates shortcuts from the surrounding text direction', () => {
	expect(formatIsolated('mod+k', 'MacIntel')).toBe('\u2066⌘K\u2069');
});

it('builds bindings from structured shortcuts', () => {
	expect(shortcutBinding({ key: 'g', primary: true, shift: true })).toBe('mod+shift+g');
});
