import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import TelegramConnectionDialog from './telegram-connection-dialog.svelte';
import '../../routes/layout.css';

afterEach(() => {
	vi.restoreAllMocks();
});

const command = {
	id: 'command-1',
	code: '/connect opbn1.once',
	bot_username: 'postmovo_bot',
	expires_at: new Date(Date.now() + 900_000).toISOString()
};

function setup(progress: { state: 'waiting' | 'connected' | 'failed'; reason?: string }[]) {
	const post = vi
		.spyOn(client, 'POST')
		.mockResolvedValue({ data: command, response: new Response() });
	vi.spyOn(client, 'GET').mockImplementation(async () => ({
		data: progress.length > 1 ? progress.shift() : progress[0],
		response: new Response()
	}));
	const onClose = vi.fn();
	const onRefresh = vi.fn(async () => {});
	render(TelegramConnectionDialog, { workspaceID: 'studio', onClose, onRefresh });
	return { post, onClose, onRefresh };
}

it('asks for no chat ID and closes by itself once the channel is connected', async () => {
	const { post, onClose, onRefresh } = setup([{ state: 'waiting' }, { state: 'connected' }]);
	await expect
		.element(page.getByRole('textbox', { name: 'Connection command' }))
		.toHaveValue(command.code);
	await expect
		.element(page.getByRole('link', { name: 'Add to a channel' }))
		.toHaveAttribute('href', expect.stringMatching(/^https:\/\/t\.me\/postmovo_bot\?startchannel/));
	expect(post).toHaveBeenCalledExactlyOnceWith('/accounts/telegram/connection-code', {
		body: { workspace_id: 'studio' }
	});
	await expect.poll(() => onClose, { timeout: 8000 }).toHaveBeenCalledOnce();
	expect(onRefresh).toHaveBeenCalledOnce();
});

it('says why a channel was refused and offers a new command', async () => {
	const { post, onClose } = setup([{ state: 'failed', reason: 'connected_elsewhere' }]);
	await expect
		.element(page.getByText('Another workspace already uses this channel or group.'), {
			timeout: 6000
		})
		.toBeVisible();
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect.poll(() => post).toHaveBeenCalledTimes(2);
	expect(onClose).not.toHaveBeenCalled();
});
