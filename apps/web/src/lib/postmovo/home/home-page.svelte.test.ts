import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { connectDialog } from '../channels/connect-dialog.svelte.ts';
import { clearPage, renderPage } from '../kit/page.test-support.ts';
import HomePage from './home-page.svelte';
import '../../../routes/layout.css';

const channel = {
	id: 'channel-1',
	platform: 'bluesky',
	display_name: 'Ana Lima',
	account_username: 'ana.example',
	is_active: true
};
const answers = {
	'/api-tokens': [],
	'/scorecard': { streak: { weeks: 3, on_track: true } }
};

afterEach(() => {
	clearPage();
	connectDialog.open = false;
	localStorage.clear();
});

it('leads a workspace without a channel to connecting one, and to nothing it cannot do yet', async () => {
	renderPage(HomePage, { ...answers, '/accounts': [] });
	await expect.element(page.getByText('Connect your first channel')).toBeVisible();
	await page.getByRole('button', { name: 'Connect', exact: true }).click();
	expect(connectDialog.open).toBe(true);
	expect(connectDialog.network).toBe('');
	connectDialog.open = false;
	await page.getByRole('button', { name: 'Connect Bluesky' }).click();
	expect(connectDialog.open).toBe(true);
	expect(connectDialog.network).toBe('bluesky');
	await expect.element(page.getByTestId('home-new-post')).not.toBeInTheDocument();
	await expect.element(page.getByTestId('home-score')).not.toBeInTheDocument();
});

it('starts a post and sets the first goal once there is a channel', async () => {
	vi.spyOn(workspaceCtx, 'settingsWorkspaceID', 'get').mockReturnValue('workspace-1');
	renderPage(HomePage, { ...answers, '/accounts': [channel] });
	await expect.element(page.getByText('1 connected')).toBeVisible();
	await expect
		.element(page.getByRole('button', { name: 'Connect Bluesky' }))
		.not.toBeInTheDocument();
	await expect.element(page.getByTestId('home-new-post')).toHaveAttribute('href', '/');
	await expect
		.element(page.getByTestId('home-set-goal'))
		.toHaveAttribute('href', '/queues?channel=channel-1&goal=set');
});
