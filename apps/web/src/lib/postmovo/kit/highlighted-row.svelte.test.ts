import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import Fixture from './highlighted-row.fixture.svelte';
import '../../../routes/layout.css';

const white = 'rgb(255, 255, 255)';

/** The colours of a row's network mark, its name and the muted word beside it. */
function colours(row: Element) {
	const colour = (part: Element | null) => part && getComputedStyle(part).color;
	return {
		mark: colour(row.querySelector('.text-white svg')),
		name: colour(row),
		muted: colour(row.querySelector('.text-muted-foreground'))
	};
}

it('keeps the colours of a network mark in the highlighted row of a select', async () => {
	await render(Fixture);
	await page.getByText('All accounts').click();
	const option = page
		.getByRole('listbox')
		.last()
		.getByRole('option', { name: /Little shop/ });
	await option.hover();
	await expect.element(option).toHaveAttribute('data-highlighted');
	const seen = colours(option.element());
	expect(seen.mark).toBe(white);
	expect(seen.muted).toBe(seen.name);
});

it('keeps them in every kind of menu row', async () => {
	await render(Fixture);
	await page.getByRole('button', { name: 'Menu' }).click();
	const rows = page.getByRole('menu').getByText('Little shop');
	await expect.poll(() => rows.elements().length).toBe(3);
	for (const row of rows.all()) {
		await row.hover();
		await expect.poll(() => row.element().matches(':focus')).toBe(true);
		const seen = colours(row.element());
		expect(seen.mark).toBe(white);
		expect(seen.muted).toBe(seen.name);
	}
});

it('keeps them in the chosen row of a search list', async () => {
	await render(Fixture);
	const row = page.getByRole('option', { name: /Little shop/ });
	await expect.element(row).toHaveAttribute('data-selected');
	const seen = colours(row.element());
	expect(seen.mark).toBe(white);
	expect(seen.muted).toBe(seen.name);
});
