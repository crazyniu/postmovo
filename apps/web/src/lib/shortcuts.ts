/**
 * One shortcut display format for every menu, tooltip and help surface:
 * ⌘ ⌥ ⇧ glyphs on macOS and iOS (`⇧⌘K`), `Ctrl+Shift+K` elsewhere. A binding
 * is its modifiers and one letter or digit (`mod+shift+k`, `alt+c`), where
 * `mod` is ⌘ on Apple systems and Ctrl elsewhere.
 */

// In the order Apple writes them.
const MODIFIERS = [
	{ token: 'alt', glyph: '⌥', name: 'Alt' },
	{ token: 'shift', glyph: '⇧', name: 'Shift' },
	{ token: 'mod', glyph: '⌘', name: 'Ctrl' }
] as const;
const NAMED_ORDER = ['mod', 'alt', 'shift'];

/** Send feedback from anywhere, while typing too. */
export const FEEDBACK_SHORTCUT = 'mod+alt+f';

function parse(binding: string) {
	const tokens = binding.toLowerCase().split('+').filter(Boolean);
	const held = (token: string) => tokens.includes(token);
	const key = tokens.find((token) => !NAMED_ORDER.includes(token)) ?? '';
	return { held, key };
}

/** True on macOS and iOS, where shortcuts show ⌘ ⌥ ⇧ glyphs instead of Ctrl, Alt and Shift. */
export function isApplePlatform(platformValue?: string): boolean {
	// SAFETY: userAgentData is optional here because Safari and Firefox lack it, and every read below is guarded.
	const navigatorValue = globalThis.navigator as
		| (Navigator & { userAgentData?: { platform?: string } })
		| undefined;
	const platform = (
		platformValue ??
		(navigatorValue?.userAgentData?.platform ||
			navigatorValue?.platform ||
			navigatorValue?.userAgent ||
			'Windows')
	).toLowerCase();
	return platform.includes('mac') || platform.includes('iphone') || platform.includes('ipad');
}

export function eventMatchesShortcut(event: KeyboardEvent, binding: string): boolean {
	const { held, key } = parse(binding);
	// ⌥ changes the letter a Mac types, so the physical key counts first.
	const pressed = /^(?:Key|Digit)(\w)$/.exec(event.code)?.[1] ?? event.key;
	return (
		pressed.toLowerCase() === key &&
		(event.ctrlKey || event.metaKey) === held('mod') &&
		event.altKey === held('alt') &&
		event.shiftKey === held('shift')
	);
}

export function isFeedbackShortcut(event: KeyboardEvent) {
	return !event.repeat && !event.isComposing && eventMatchesShortcut(event, FEEDBACK_SHORTCUT);
}

/**
 * The result is wrapped in Unicode left-to-right isolates so `⌘K` never
 * reorders to `K⌘` inside right-to-left text such as Arabic tooltips.
 */
export function formatShortcut(binding: string, platform?: string): string {
	if (!binding) return '';
	const { held, key } = parse(binding);
	const parts = isApplePlatform(platform)
		? MODIFIERS.filter(({ token }) => held(token)).map(({ glyph }) => glyph)
		: MODIFIERS.toSorted(
				(left, right) => NAMED_ORDER.indexOf(left.token) - NAMED_ORDER.indexOf(right.token)
			)
				.filter(({ token }) => held(token))
				.map(({ name }) => name);
	const text = [...parts, key.toUpperCase()].join(isApplePlatform(platform) ? '' : '+');
	return `\u2066${text}\u2069`;
}

/** Cmd+Enter on macOS and Ctrl+Enter elsewhere submits a reply. */
export function isSubmitShortcut(
	event: Pick<KeyboardEvent, 'key' | 'metaKey' | 'ctrlKey' | 'isComposing'>
): boolean {
	return event.key === 'Enter' && (event.metaKey || event.ctrlKey) && !event.isComposing;
}
