// What a list shows stands in the address, so a view can be saved, shared and
// returned to.
import { goto } from '$app/navigation';
import { page } from '$app/state';

type AddressChanges = Record<string, string | readonly string[]>;

let waiting: AddressChanges | undefined;

/**
 * Sets parts of the address; an empty value takes one out. Changes made at
 * once, such as clearing several filters, go there together.
 */
export function changeAddress(changes: AddressChanges) {
	if (waiting) {
		Object.assign(waiting, changes);
		return;
	}
	const together = { ...changes };
	waiting = together;
	queueMicrotask(() => {
		waiting = undefined;
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(together)) {
			const text = [value].flat().join(',');
			if (text) url.searchParams.set(key, text);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	});
}

/** The values of one part of the address, which holds them with commas. */
export const addressList = (name: string): string[] =>
	(page.url.searchParams.get(name) ?? '').split(',').filter(Boolean);
