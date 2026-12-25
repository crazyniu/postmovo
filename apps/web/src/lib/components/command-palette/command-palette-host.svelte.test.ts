import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { clearPage, inApp, serve } from '#lib/postmovo/kit/page.test-support.ts';
import CommandPaletteHost from './command-palette-host.svelte';
import { commandPalette } from './palette-store.svelte.ts';

afterEach(() => {
	commandPalette.close();
	commandPalette.shortcutsOpen = false;
	document.querySelector('[data-test-field]')?.remove();
	clearPage();
});

it('runs a command by its keys, but leaves the letters typed into a field alone', async () => {
	const copied = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	serve({});
	render(CommandPaletteHost, {}, inApp);
	const field = document.createElement('input');
	field.dataset.testField = '';
	document.body.append(field);

	field.focus();
	await userEvent.keyboard('cu?/');
	expect(field.value).toBe('cu?/');
	expect(commandPalette.isOpen).toBe(false);
	field.blur();
	await userEvent.keyboard('cu');
	await expect.poll(() => copied.mock.calls.length).toBe(1);
	expect(new URL(copied.mock.calls[0]![0]).searchParams.get('workspace_id')).toBe('workspace-1');

	await userEvent.keyboard('?');
	const shortcuts = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
	await expect.element(shortcuts.getByText('Copy link to this page')).toBeVisible();
	await expect.element(shortcuts.getByText('Connections')).toBeVisible();
});

it('opens on a slash and offers what can be done with the channel somebody names', async () => {
	const copied = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	const channel = (id: string, name: string) => ({
		id,
		platform: 'bluesky',
		display_name: name,
		account_username: `${id}.example`,
		is_active: true
	});
	serve({ '/accounts': [channel('ana', 'Ana Lima'), channel('ben', 'Ben Roth')] });
	render(CommandPaletteHost, {}, inApp);
	await userEvent.keyboard('/');
	const search = page.getByTestId('command-palette-input');
	await expect.element(search).toHaveValue('');
	const items = page.getByTestId('command-palette-item');
	await search.fill('b');
	await expect.element(items.filter({ hasText: 'Ben Roth' }).first()).toBeVisible();
	await search.fill('ana');
	await expect.element(items.filter({ hasText: 'Copy channel ID' })).toHaveTextContent('Ana Lima');
	await expect.element(items.filter({ hasText: 'Reconnect' })).toBeVisible();
	await expect.element(page.getByText('Ben Roth')).not.toBeInTheDocument();
	await items.filter({ hasText: 'Copy channel ID' }).click();
	await expect.poll(() => copied.mock.calls[0]?.[0]).toBe('ana');
});
