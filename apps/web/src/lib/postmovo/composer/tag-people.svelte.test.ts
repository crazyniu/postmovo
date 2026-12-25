import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';
import { taggedNames } from './instagram-people.ts';
import Fixture from './tag-people.fixture.svelte';

const names = () => {
	const stored: Record<string, string> = JSON.parse(
		document.querySelector('[data-testid="tags"]')?.textContent ?? '{}'
	);
	return Object.fromEntries(Object.entries(stored).map(([id, tags]) => [id, taggedNames(tags)]));
};

it('tags people on the chosen file and brings them back after switching off', async () => {
	const screen = await render(Fixture, { start: { one: '', two: '' } });
	const onOff = screen.getByRole('switch', { name: 'Tag people' });
	await expect.element(screen.getByPlaceholder('@username')).not.toBeInTheDocument();
	await onOff.click();
	await screen.getByPlaceholder('@username').fill('@ana');
	await userEvent.keyboard('{Enter}');
	await screen.getByRole('radio', { name: 'File 2' }).click();
	await screen.getByPlaceholder('@username').fill('ben, eva');
	await userEvent.keyboard('{Enter}');
	expect(names()).toEqual({ one: ['ana'], two: ['ben', 'eva'] });

	await onOff.click();
	expect(names()).toEqual({ one: [], two: [] });
	await onOff.click();
	expect(names()).toEqual({ one: ['ana'], two: ['ben', 'eva'] });
});

it('refuses what cannot be a username and keeps it to be corrected', async () => {
	const screen = await render(Fixture, { start: { one: '' } });
	await screen.getByRole('switch', { name: 'Tag people' }).click();
	const input = screen.getByPlaceholder('@username');
	await input.fill('ana@example.com');
	await userEvent.keyboard('{Enter}');
	await expect.element(screen.getByRole('alert')).toBeVisible();
	await expect.element(input).toHaveValue('ana@example.com');
	expect(names()).toEqual({ one: [] });
});
