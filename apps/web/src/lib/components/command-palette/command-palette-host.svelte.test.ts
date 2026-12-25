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
	await userEvent.keyboard('cu?');
	expect(field.value).toBe('cu?');
	field.blur();
	await userEvent.keyboard('cu');
	await expect.poll(() => copied.mock.calls.length).toBe(1);
	expect(new URL(copied.mock.calls[0]![0]).searchParams.get('workspace_id')).toBe('workspace-1');

	await userEvent.keyboard('?');
	const shortcuts = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
	await expect.element(shortcuts.getByText('Copy link to this page')).toBeVisible();
	await expect.element(shortcuts.getByText('Connections')).toBeVisible();
});
