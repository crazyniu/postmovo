// What the open composer puts in its frame's title bar. The frame owns the bar;
// the composer owns the state behind the tags, the save mark and the menu, so
// it hands the frame snippets to render there.
import type { Snippet } from 'svelte';

let leading = $state.raw<Snippet>();
let actions = $state.raw<Snippet>();

export const composerHeader = {
	/** Beside the title: the post's tags. */
	get leading() {
		return leading;
	},
	/** Before Close: the save mark and what can be done with the post. */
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
	}
};
