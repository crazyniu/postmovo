import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import type { SocialAccount } from '#lib/api/client.ts';
import ChannelRow from './channel-row.svelte';
import '../../../routes/layout.css';

function channel(active: boolean, needsReconnect = false): SocialAccount {
	// SAFETY: the row reads only these fields; the others stay unset.
	return {
		id: 'ch-1',
		platform: 'instagram',
		is_active: active,
		needs_reconnect: needsReconnect,
		account_username: 'littlejoy'
	} as SocialAccount;
}

function handlers() {
	return { onrefresh: vi.fn(), onpause: vi.fn(), onresume: vi.fn(), ondisconnect: vi.fn() };
}

it('asks for a refresh only when a channel lost access', async () => {
	const on = handlers();
	const props = {
		name: 'littlejoy',
		kind: 'Instagram',
		paused: false,
		canConnect: true,
		canDisconnect: true,
		...on
	};
	const view = render(ChannelRow, { channel: channel(false), ...props });

	await expect.element(page.getByTestId('settings-channel-refresh-needed')).toBeVisible();
	await page.getByRole('button', { name: 'Refresh', exact: true }).click();
	expect(on.onrefresh).toHaveBeenCalledOnce();

	await view.rerender({ channel: channel(true), ...props });
	await expect.element(page.getByTestId('settings-channel-refresh-needed')).not.toBeInTheDocument();

	// Still connected, but its sign-in expired.
	await view.rerender({ channel: channel(true, true), ...props });
	await expect.element(page.getByTestId('settings-channel-refresh-needed')).toBeVisible();
});

it('offers Resume queue for a paused channel', async () => {
	const on = handlers();
	render(ChannelRow, {
		channel: channel(true),
		name: 'littlejoy',
		kind: 'Instagram',
		paused: true,
		canConnect: true,
		canDisconnect: true,
		...on
	});

	await expect.element(page.getByText('Queue paused')).toBeVisible();
	await page.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Resume queue' }).click();
	expect(on.onresume).toHaveBeenCalledOnce();
	expect(on.onpause).not.toHaveBeenCalled();
});
