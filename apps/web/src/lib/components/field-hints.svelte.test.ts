import { expect, test, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import DrawerFixture from './field-hints-drawer.fixture.svelte';
import Fixture from './field-hints.fixture.svelte';

test('names the first wrong field, then lets the form go', async () => {
	const onsend = vi.fn();
	await render(Fixture, { onsend });
	const email = page.getByRole('textbox', { name: 'Email' });
	const send = page.getByRole('button', { name: 'Send' });

	await send.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('This field is required.');
	await expect.element(email).toHaveFocus();
	await expect.element(email).toHaveAttribute('aria-invalid', 'true');
	await expect.element(page.getByRole('textbox', { name: 'Name' })).toHaveAttribute('aria-invalid');

	await email.fill('someone');
	await expect.element(page.getByRole('alert')).not.toBeInTheDocument();
	await send.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Enter an email address like');

	await email.fill('someone@example.com');
	await expect.element(email).not.toHaveAttribute('aria-invalid');
	await page.getByRole('textbox', { name: 'Name' }).fill('Someone');
	await send.click();
	expect(onsend).toHaveBeenCalledOnce();
});

test('stands above a drawer and lets clicks through', async () => {
	await render(DrawerFixture);
	await page.getByRole('button', { name: 'Open' }).click();
	await page.getByRole('button', { name: 'Send' }).click();
	const hint = page.getByRole('alert');
	await expect.element(hint).toBeVisible();
	const layer = (element: Element | null) => Number(getComputedStyle(element!).zIndex);
	const wrapper = hint.element().parentElement!;
	// The library gives the wrapper its layer a moment after the hint shows.
	await expect
		.poll(() => layer(wrapper))
		.toBeGreaterThan(layer(page.getByRole('dialog').element()));
	for (const part of [wrapper, hint.element()])
		expect(getComputedStyle(part).pointerEvents).toBe('none');
});
