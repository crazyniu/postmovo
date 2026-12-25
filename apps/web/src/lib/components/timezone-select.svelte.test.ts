import { expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import TimezoneSelect from './timezone-select.svelte';

it('finds a zone by its city and hands it over', async () => {
	const onchange = vi.fn();
	const screen = await render(TimezoneSelect, { id: 'zone', value: 'Europe/Lisbon', onchange });
	await screen.getByRole('button', { name: /Lisbon/ }).click();
	await userEvent.fill(screen.getByRole('combobox').element(), 'taip');
	await screen.getByRole('option', { name: /Taipei/ }).click();
	expect(onchange).toHaveBeenCalledExactlyOnceWith('Asia/Taipei');
	await expect.element(screen.getByRole('button', { name: /Taipei/ })).toBeVisible();
});
