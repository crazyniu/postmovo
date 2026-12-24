// PostMovo fork: the title of the page on screen, for the top bar. Each page
// header registers its own; the one that mounted last is shown, and leaving a
// page brings the one below it back.
import { untrack } from 'svelte';

class PageTitle {
	#titles = $state.raw<{ owner: symbol; title: string }[]>([]);

	get current(): string {
		return this.#titles.at(-1)?.title ?? '';
	}

	set(owner: symbol, title: string) {
		const titles = untrack(() => this.#titles);
		this.#titles = titles.some((entry) => entry.owner === owner)
			? titles.map((entry) => (entry.owner === owner ? { owner, title } : entry))
			: [...titles, { owner, title }];
	}

	clear(owner: symbol) {
		this.#titles = untrack(() => this.#titles).filter((entry) => entry.owner !== owner);
	}
}

export const pageTitle = new PageTitle();
