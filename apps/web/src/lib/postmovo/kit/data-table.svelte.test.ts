import { expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import DataTable from './data-table.svelte';

const rows = [
	{ name: 'Beta', used: 3 },
	{ name: 'Alpha', used: 12 },
	{ name: 'Gamma', used: undefined }
];
type Row = (typeof rows)[number];

it('sorts by the column whose head is clicked, and opens the row that stands there', async () => {
	const onopen = vi.fn();
	await render(DataTable<Row>, {
		label: 'Keys',
		rows,
		columns: [
			{ id: 'name', label: 'Name', text: (row) => row.name, by: (row) => row.name },
			{ id: 'used', label: 'Used', text: (row) => String(row.used ?? '–'), by: (row) => row.used },
			{ id: 'plain', label: 'Plain', text: () => 'x' }
		],
		rowId: (row) => row.name,
		rowName: (row) => row.name,
		rowTestId: 'row',
		onopen
	});
	const shown = () =>
		page
			.getByTestId('row')
			.elements()
			.map((row) => row.querySelector('td')?.textContent?.trim());
	await expect.poll(shown).toEqual(['Beta', 'Alpha', 'Gamma']);

	await page.getByRole('button', { name: 'Used' }).click();
	await expect.poll(shown).toEqual(['Alpha', 'Beta', 'Gamma']);
	const direction = () =>
		page.getByRole('button', { name: 'Used' }).element().closest('th')?.getAttribute('aria-sort');
	await expect.poll(direction).toBe('descending');
	await page.getByTestId('row').first().click();
	expect(onopen).toHaveBeenCalledWith(rows[1]);

	await page.getByRole('button', { name: 'Used' }).click();
	await expect.poll(direction).toBe('ascending');
	await expect.poll(shown).toEqual(['Beta', 'Alpha', 'Gamma']);
	await page.getByRole('button', { name: 'Name' }).click();
	await expect.poll(shown).toEqual(['Alpha', 'Beta', 'Gamma']);
	await expect.element(page.getByRole('button', { name: 'Plain' })).not.toBeInTheDocument();
});
