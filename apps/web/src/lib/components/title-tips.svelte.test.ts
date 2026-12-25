import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import Fixture from './title-tips.fixture.svelte';
import '../../routes/layout.css';

const shown = () =>
	[...document.querySelectorAll('[data-slot="tooltip-content"][data-state$="open"]')].map((tip) =>
		tip.textContent?.trim()
	);

it('shows a title as the shared tooltip, keeps up with it and gives it back', async () => {
	const screen = await render(Fixture, { hint: 'Copy the address' });
	const copy = page.getByRole('button', { name: 'Copy' });
	await copy.hover();
	await expect.poll(shown).toEqual(['Copy the address']);
	// The browser has nothing of its own to show meanwhile.
	await expect.element(copy).toHaveAttribute('title', '');
	await expect.element(copy).toHaveAccessibleDescription('Copy the address');

	await screen.rerender({ hint: 'Copied' });
	await expect.poll(shown).toEqual(['Copied']);
	await expect.element(copy).toHaveAttribute('title', '');

	await page.getByText('Plain').hover();
	await expect.poll(shown).toEqual([]);
	await expect.element(copy).toHaveAttribute('title', 'Copied');
	await expect.element(copy).not.toHaveAttribute('aria-description');
});

it('goes away for good when the title does', async () => {
	const screen = await render(Fixture, { hint: 'Nothing chosen yet' });
	const copy = page.getByRole('button', { name: 'Copy' });
	await copy.hover();
	await expect.poll(shown).toEqual(['Nothing chosen yet']);
	await screen.rerender({ hint: undefined });
	await expect.poll(shown).toEqual([]);
	await page.getByText('Plain').hover();
	await expect.element(copy).not.toHaveAttribute('title');
});

it('leaves a control its only name and does not repeat readable text', async () => {
	await render(Fixture, {});
	const refresh = page.getByRole('button', { name: 'Refresh' });
	await refresh.hover();
	await expect.poll(shown).toEqual(['Refresh']);
	await expect.element(refresh).toHaveAccessibleName('Refresh');
	await page.getByText('Readable').hover();
	await expect.poll(shown).toEqual([]);
	await new Promise((resolve) => setTimeout(resolve, 600));
	expect(shown()).toEqual([]);
});
