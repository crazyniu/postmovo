// PostMovo fork: what the open composer puts in its frame's title bar. The
// frame owns the bar; the composer owns the state behind Tags, Tools and
// Preview, so it hands the frame snippets to render there.
import type { Snippet } from 'svelte';

const storageKey = 'postmovo.composer.expanded';

function readExpanded() {
	try {
		return globalThis.localStorage?.getItem(storageKey) === '1';
	} catch {
		return false;
	}
}

let leading = $state.raw<Snippet>();
let actions = $state.raw<Snippet>();
let expanded = $state(readExpanded());

export const composerHeader = {
	/** Beside the title: the post's tags. */
	get leading() {
		return leading;
	},
	/** Before Close: Tools and Preview. */
	get actions() {
		return actions;
	},
	/** Fills the bar while a composer is mounted; the returned function clears it. */
	fill(parts: { leading: Snippet; actions: Snippet }) {
		leading = parts.leading;
		actions = parts.actions;
		return () => {
			if (leading === parts.leading) leading = undefined;
			if (actions === parts.actions) actions = undefined;
		};
	},
	/** The dialog fills the window. Kept per browser. */
	get expanded() {
		return expanded;
	},
	set expanded(value: boolean) {
		expanded = value;
		try {
			globalThis.localStorage?.setItem(storageKey, value ? '1' : '0');
		} catch {
			// Private browsing can refuse storage; the choice then lasts for this page.
		}
	}
};
