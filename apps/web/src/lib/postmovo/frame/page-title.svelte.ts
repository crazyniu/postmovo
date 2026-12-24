// PostMovo fork: the title of the page on screen, for the top bar. Each page
// header registers its own; the one that mounted last is shown, and leaving a
// page brings the one below it back.

class PageTitle {
	// Not state: a page that goes clears its title in a teardown, and state read
	// there is what it was before the page that comes had said its own.
	#titles: { owner: symbol; title: string }[] = [];
	#current = $state('');

	get current(): string {
		return this.#current;
	}

	set(owner: symbol, title: string) {
		const known = this.#titles.find((entry) => entry.owner === owner);
		if (known) known.title = title;
		else this.#titles.push({ owner, title });
		this.#show();
	}

	clear(owner: symbol) {
		this.#titles = this.#titles.filter((entry) => entry.owner !== owner);
		this.#show();
	}

	#show() {
		this.#current = this.#titles.at(-1)?.title ?? '';
	}
}

export const pageTitle = new PageTitle();
