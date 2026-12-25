/**
 * Keys pressed one after the other, outside a field, that run a command of the
 * palette: `g` then `h` opens Home. The palette and the list of shortcuts show
 * them from this table, so what they show is what works.
 */
export const commandKeys: ReadonlyMap<string, readonly string[]> = new Map([
	['nav:home', ['g', 'h']],
	['nav:settings:channels', ['g', 'c']],
	['nav:posts', ['g', 'p']],
	['nav:queues', ['g', 'q']],
	['nav:analytics', ['g', 'a']],
	['nav:inbox', ['g', 'i']],
	['nav:media', ['g', 'm']],
	['nav:settings', ['g', 's']],
	['page:copy-link', ['c', 'u']],
	['help:shortcuts', ['?']]
]);

/** How long the first key waits for the second. */
const pauseMs = 1500;

/** Follows the keys and names the command they spell. */
export class KeySequence {
	#first = '';
	#pressedAt = 0;

	press(key: string, at: number): string | undefined {
		const first = at - this.#pressedAt <= pauseMs ? this.#first : '';
		const spelled = [...commandKeys].find(
			([, keys]) => keys.join(' ') === (keys.length > 1 ? `${first} ${key}` : key)
		)?.[0];
		this.#first = spelled ? '' : key;
		this.#pressedAt = at;
		return spelled;
	}

	reset() {
		this.#first = '';
	}
}

/** The letter on the key, also on a keyboard that writes another script. */
export function pressedKey(event: Pick<KeyboardEvent, 'key' | 'code'>): string {
	if (/^[\x20-\x7e]$/.test(event.key)) return event.key.toLowerCase();
	return /^Key(\w)$/.exec(event.code)?.[1]?.toLowerCase() ?? event.key;
}

// Where a letter is text, or picks an entry by its first letter.
const lettersCount = [
	'input',
	'textarea',
	'select',
	'[contenteditable]:not([contenteditable="false"])',
	'[aria-haspopup="listbox"]',
	...['textbox', 'combobox', 'listbox', 'menu', 'dialog', 'alertdialog'].map(
		(role) => `[role="${role}"]`
	)
].join(',');

export function takesLetters(target: EventTarget | null): boolean {
	return target instanceof Element && target.closest(lettersCount) !== null;
}
