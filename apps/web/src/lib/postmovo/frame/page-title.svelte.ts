// PostMovo fork: the title of the page on screen, for the top bar. Each page
// header registers its own; the one that mounted last is shown, and leaving a
// page brings the one below it back.

class PageTitle {
	// Not state: a page that goes clears its title in a teardown, and state read
	// there is what it was before the page that comes had said its own.
	#titles: { owner: symbol; title: string; count?: number }[] = [];
	#current = $state('');
	#count = $state<number>();

	get current(): string {
		return this.#current;
	}

	/** How many things the page lists, where the page says so. */
	get count(): number | undefined {
		return this.#count;
	}

	set(owner: symbol, title: string, count?: number) {
		const known = this.#titles.find((entry) => entry.owner === owner);
		if (known) Object.assign(known, { title, count });
		else this.#titles.push({ owner, title, count });
		this.#show();
	}

	clear(owner: symbol) {
		this.#titles = this.#titles.filter((entry) => entry.owner !== owner);
		this.#show();
	}

	#show() {
		const shown = this.#titles.at(-1);
		this.#current = shown?.title ?? '';
		this.#count = shown?.count;
	}
}

export const pageTitle = new PageTitle();
