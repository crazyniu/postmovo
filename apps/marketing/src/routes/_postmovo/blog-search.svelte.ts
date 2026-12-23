import type { PostCardData } from './content/cards';

// The blog search text, shared by the box in the blog bar and the post list it filters.
// It lives outside the address so that typing filters at once, without a navigation.
// A list page holds only its own cards, so the search fetches every post's card once.
export const blogSearch = $state<{
	query: string;
	cards: readonly PostCardData[] | undefined;
	failed: boolean;
}>({ query: '', cards: undefined, failed: false });

let loading: Promise<void> | undefined;

export function loadBlogSearch() {
	if (blogSearch.cards) return;
	blogSearch.failed = false;
	loading ??= fetch('/blog/search.json')
		.then(async (response) => {
			if (!response.ok) throw new Error(`Blog search answered ${response.status}`);
			blogSearch.cards = await response.json();
		})
		.catch(() => {
			blogSearch.failed = true;
		})
		.finally(() => {
			loading = undefined;
		});
}
