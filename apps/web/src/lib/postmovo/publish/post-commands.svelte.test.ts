import { afterEach, expect, it, vi } from 'vitest';
import { client, type SocialAccount } from '#lib/api/client.ts';
import { accepted, clearPage, serve } from '../kit/page.test-support.ts';
import { PostCommands } from './post-commands.svelte.ts';
import type { Publication, Rendition } from './queue.ts';

const review = vi.fn<(post: Publication) => (() => void) | undefined>();
const accounts = new Map<string, SocialAccount>();
const commandsFor = (canEdit = true) =>
	new PostCommands(() => ({
		canEdit,
		account: (rendition) => accounts.get(rendition.social_account_id),
		accountName: (rendition) => rendition.social_account_id,
		open: vi.fn(),
		close: async () => {},
		refresh: vi.fn(),
		review
	}));

function post(status: string, ...renditions: Partial<Rendition>[]): Publication {
	// SAFETY: the commands read only these fields; the others stay unset.
	return {
		id: 'post-1',
		workspace_id: 'workspace-1',
		status,
		renditions: renditions.map((fields, index) => ({
			id: `rendition-${index}`,
			social_account_id: `account-${index}`,
			target_key: `target-${index}`,
			platform: 'mastodon',
			...fields
		}))
	} as Publication;
}
const refused = (recovery_action: string, error_kind = ''): Partial<Rendition> => ({
	status: 'failed',
	// SAFETY: the next step is read from these two fields.
	delivery: { recovery_action, error_kind } as Rendition['delivery']
});

afterEach(() => {
	accounts.clear();
	review.mockReset();
	clearPage();
});

it('sends a failed post again only where that cannot post it twice', async () => {
	serve({});
	const send = vi.spyOn(client, 'POST').mockResolvedValue(accepted({}));
	const commands = commandsFor();
	const step = commands.next(
		post(
			'failed',
			{ status: 'published' },
			refused('retry'),
			refused('reconcile'),
			refused('manual_resolution'),
			{ status: 'failed' }
		)
	);
	expect(step?.id).toBe('retry');
	step?.run();
	await expect.poll(() => commands.busy).toBe('');
	expect(send).toHaveBeenCalledTimes(2);
	for (const index of [1, 4]) {
		expect(send).toHaveBeenCalledWith('/publications/{id}/renditions/{account_id}/retry', {
			params: {
				path: { id: 'post-1', account_id: `account-${index}` },
				query: { target_key: `target-${index}` }
			}
		});
	}
});

it('names the one step that helps, and none where a person has nothing to do', () => {
	serve({});
	const next = (value: Publication, canEdit = true) => commandsFor(canEdit).next(value)?.id;
	expect(next(post('failed', refused('retry', 'validation')))).toBe('edit-retry');
	expect(next(post('failed', refused('reconcile')))).toBeUndefined();
	expect(next(post('scheduled', { status: 'failed', error_retryable: true }))).toBeUndefined();
	expect(next(post('failed', refused('retry')), false)).toBeUndefined();
	expect(
		next({ ...post('failed', refused('retry')), failure_dismissed_at: '2026-12-25T00:00:00Z' })
	).toBeUndefined();
	expect(next(post('scheduled', { status: 'scheduled' }))).toBeUndefined();

	// SAFETY: whether the account is signed out is read from these fields.
	accounts.set('account-0', { id: 'account-0', needs_reconnect: true } as SocialAccount);
	expect(next(post('failed', refused('retry')))).toBe('reconnect');
	expect(next(post('scheduled', { status: 'scheduled' }))).toBe('reconnect');
	expect(next(post('published', { status: 'published' }))).toBeUndefined();

	const open = vi.fn();
	review.mockReturnValue(open);
	const waiting = commandsFor(false).next(post('draft', { status: 'draft' }));
	expect(waiting?.id).toBe('review');
	waiting?.run();
	expect(open).toHaveBeenCalledOnce();
});
