// What a page shows stands in its address, so it can be saved, shared and
// returned to. A change replaces the entry: Back leaves the page.
import { goto } from '$app/navigation';
import { page } from '$app/state';

/** Where the last change leads while the app is still on its way there. */
let ahead: URL | undefined;

/** Sets these parameters and leaves the others; an empty one is taken out. */
export async function setAddress(
	changes: Record<string, string | readonly string[]>
): Promise<void> {
	const url = new URL((ahead ?? page.url).href);
	for (const [key, value] of Object.entries(changes)) {
		const text = [value].flat().join(',');
		if (text) url.searchParams.set(key, text);
		else url.searchParams.delete(key);
	}
	ahead = url;
	try {
		await goto(url, { replace: true, reset: false });
	} finally {
		if (ahead === url) ahead = undefined;
	}
}

/** The values of a parameter that holds several. */
export const addressList = (name: string): string[] =>
	(page.url.searchParams.get(name) ?? '').split(',').filter(Boolean);
