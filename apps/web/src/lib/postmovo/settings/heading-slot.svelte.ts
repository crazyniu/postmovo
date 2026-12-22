// PostMovo fork: what the open Settings panel puts in the page's title bar. The
// page owns the bar; the panel owns its short introduction and its main action.
import { getContext, setContext, type Snippet } from 'svelte';

const key = Symbol('postmovo-settings-heading');

export type SettingsHeadingParts = {
	/** One line under the title. */
	intro?: string;
	/** Replaces the line when it is more than text, such as a usage meter. */
	meta?: Snippet;
	/** At the end of the title bar: the panel's main action. */
	actions?: Snippet;
};

class SettingsHeadingSlot {
	#parts = $state.raw<SettingsHeadingParts>();

	get parts() {
		return this.#parts;
	}

	/** Fills the bar while a panel is mounted; the returned function clears it. */
	fill(parts: SettingsHeadingParts) {
		this.#parts = parts;
		return () => {
			if (this.#parts === parts) this.#parts = undefined;
		};
	}
}

export function provideSettingsHeading() {
	return setContext(key, new SettingsHeadingSlot());
}

export function useSettingsHeading() {
	return getContext<SettingsHeadingSlot | undefined>(key);
}
