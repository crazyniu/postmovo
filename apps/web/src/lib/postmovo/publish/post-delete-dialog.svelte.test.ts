import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, inApp, serve } from '../kit/page.test-support.ts';
import PostCommandDialogs from './post-command-dialogs.svelte';
import { PostCommands } from './post-commands.svelte.ts';
import type { Publication, Rendition } from './queue.ts';
import '../../../routes/layout.css';

type Sent = { platform: string; deletion: Partial<NonNullable<Rendition['network_deletion']>> };
function post(id: string, sent: Sent[], status = 'published'): Publication {
	// SAFETY: deleting reads only these fields; the others stay unset.
	return {
		id,
		workspace_id: 'workspace-1',
		status,
		revision: 3,
		renditions: sent.map(({ platform, deletion }) => ({
			id: `${id}-${platform}`,
			social_account_id: `${id}-${platform}`,
			platform,
			status: 'published',
			network_deletion: { supported: true, reconnect_required: false, ...deletion }
		}))
	} as Publication;
}
/** What a request names in its path. */
type Request = { params: { path: { id: string; account_id?: string } } };
const deleted: string[] = [];
const refusals = new Map<string, string>();
const asked: string[] = [];

async function show(...posts: Publication[]) {
	const commands = new PostCommands(() => ({
		canEdit: true,
		account: () => undefined,
		accountName: (rendition) => rendition.social_account_id,
		open: () => {},
		close: async () => {},
		refresh: () => {},
		review: () => undefined
	}));
	await render(
		PostCommandDialogs,
		{
			commands,
			workspaceId: 'workspace-1',
			timeZone: 'UTC',
			tags: [],
			tagIds: [],
			accountName: () => '',
			formatDateTime: () => ''
		},
		inApp
	);
	commands.deleteMany(posts);
	return page.getByRole('alertdialog');
}

beforeEach(() => {
	deleted.length = 0;
	asked.length = 0;
	refusals.clear();
	serve({});
	vi.spyOn(client, 'POST').mockImplementation(async (_path, request?: Request) => {
		const account = request?.params.path.account_id ?? '';
		asked.push(account);
		const reason = refusals.get(account);
		return accepted(
			reason ? { state: 'failed', error_message: reason } : { supported: true, state: 'deleted' }
		);
	});
	vi.spyOn(client, 'DELETE').mockImplementation(async (_path, request?: Request) => {
		deleted.push(request?.params.path.id ?? '');
		return accepted();
	});
});
afterEach(clearPage);

it('leaves the networks alone unless they are chosen', async () => {
	const dialog = await show(post('one', [{ platform: 'facebook', deletion: {} }]));
	await dialog.getByRole('button', { name: 'Delete', exact: true }).click();
	await expect.element(dialog).not.toBeInTheDocument();
	expect(asked).toEqual([]);
	expect(deleted).toEqual(['one']);
});

it('deletes from the networks first, and keeps a post that one still has, with the reason', async () => {
	refusals.set('two-youtube', 'The video is locked.');
	const dialog = await show(
		post('one', [{ platform: 'facebook', deletion: {} }]),
		post('two', [
			{ platform: 'facebook', deletion: {} },
			{ platform: 'youtube', deletion: {} }
		]),
		post('draft', [], 'draft')
	);
	await dialog.getByRole('radio', { name: 'Also from Facebook, YouTube' }).click();
	await dialog.getByRole('button', { name: 'Delete everywhere' }).click();
	await expect.element(dialog.getByText('YouTube: The video is locked.')).toBeVisible();
	expect(asked.toSorted()).toEqual(['one-facebook', 'two-facebook', 'two-youtube']);
	expect(deleted.toSorted()).toEqual(['draft', 'one']);

	// The next try is only about the post that is left.
	refusals.clear();
	await dialog.getByRole('button', { name: 'Delete everywhere' }).click();
	await expect.element(dialog).not.toBeInTheDocument();
	expect(deleted).toContain('two');
});

it('says which network cannot delete the post and keeps it here', async () => {
	const fixed = { supported: false, unsupported_reason: 'Delete it in the TikTok app.' };
	const both = await show(
		post('one', [
			{ platform: 'tiktok', deletion: fixed },
			{ platform: 'facebook', deletion: {} },
			{ platform: 'bluesky', deletion: { state: 'deleted' } }
		])
	);
	await both.getByRole('radio', { name: 'Also from Facebook', exact: true }).click();
	await expect.element(both.getByText(/^TikTok/)).toBeVisible();
	await both.getByRole('button', { name: 'Delete everywhere' }).click();
	await expect.element(both.getByText(/Delete it in the TikTok app/)).toBeVisible();
	expect(asked).toEqual(['one-facebook']);
	expect(deleted).toEqual([]);
});

it('offers no choice where no network can delete the post', async () => {
	const dialog = await show(post('one', [{ platform: 'tiktok', deletion: { supported: false } }]));
	await expect.element(dialog.getByRole('button', { name: 'Remove from PostMovo' })).toBeVisible();
	expect(dialog.getByRole('radio').elements()).toHaveLength(0);
});
