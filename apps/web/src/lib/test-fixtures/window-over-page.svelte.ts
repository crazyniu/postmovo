// SvelteKit's page with a new post open over the calendar.
const newPost = { url: new URL('https://app.example/'), route: { id: '/' }, params: {} };

interface WindowPage {
	url: URL;
	route: { id: string };
	params: Record<string, string>;
	shallow: typeof newPost | null;
}

export const page: WindowPage = $state({
	url: new URL('https://app.example/calendar'),
	route: { id: '/calendar' },
	params: {},
	shallow: newPost
});

export function openWindow() {
	page.shallow = newPost;
}

/** The browser's Back button: the window's address goes, and no navigation guard hears of it. */
export function goBack() {
	page.shallow = null;
}
