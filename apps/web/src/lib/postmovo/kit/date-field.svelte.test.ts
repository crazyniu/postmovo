import { expect, test, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import DateField from './date-field.svelte';

test('picks a day from the calendar and closes', async () => {
	const onchange = vi.fn();
	await render(DateField, { value: '2026-12-10', ariaLabel: 'From', onchange });
	await page.getByRole('button', { name: /^From: .*10/ }).click();
	await page.getByRole('button', { name: /December 15/ }).click();
	expect(onchange).toHaveBeenLastCalledWith('2026-12-15');
	await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
});

test('keeps the time beside the day and can be cleared', async () => {
	const onchange = vi.fn();
	await render(DateField, {
		value: '2026-12-10T09:30',
		withTime: true,
		clearable: true,
		ariaLabel: 'Expires',
		onchange
	});
	await page.getByRole('button', { name: /^Expires: / }).click();
	await page.getByRole('button', { name: /December 15/ }).click();
	expect(onchange).toHaveBeenLastCalledWith('2026-12-15T09:30');
	await page.getByTestId('date-time-field-time').fill('18:05');
	expect(onchange).toHaveBeenLastCalledWith('2026-12-15T18:05');
	await page.getByRole('button', { name: 'Clear' }).click();
	expect(onchange).toHaveBeenLastCalledWith('');
});
