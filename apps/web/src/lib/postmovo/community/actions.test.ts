import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { client } from '#lib/api/client.ts';
import { createCommentChanges } from './comment-changes.svelte.ts';
import type { EngagementItem } from './community.ts';
import { commentAction, discardPreparedReply, markAnswered } from './actions.ts';

const post = vi.fn();
const sent = { data: {}, response: new Response(null, { status: 200 }) };
const offline = new TypeError('Failed to fetch');

// The operation id of each reply request, in order.
const operations = () =>
	post.mock.calls
		.filter(([path]) => path === '/engagement/{item_id}/actions')
		.map(([, options]) => JSON.stringify(options).match(/"client_operation_id":"([^"]+)"/)?.[1]);

beforeEach(() => {
	post.mockReset();
	vi.spyOn(client, 'POST').mockImplementation(post);
});
afterEach(() => vi.restoreAllMocks());

describe('community actions', () => {
	it('reports a reply that could not be sent and retries it under the same id', async () => {
		post.mockRejectedValueOnce(offline);
		expect(await commentAction('user', 'ws', { id: 'c1' }, 'reply', 'Thanks')).toEqual({
			ok: false,
			error: offline
		});
		post.mockResolvedValue(sent);
		expect(await commentAction('user', 'ws', { id: 'c1' }, 'reply', 'Thanks')).toEqual({
			ok: true
		});

		const [first, second] = operations();
		expect(first).toBeTruthy();
		expect(second).toBe(first);
	});

	it('leaves marking a replied comment answered to the server, which can take it back', async () => {
		post.mockResolvedValueOnce(sent);

		expect(await commentAction('user', 'ws', { id: 'c2' }, 'reply', 'Hello')).toEqual({ ok: true });
		expect(post.mock.calls.map(([path]) => path)).toEqual(['/engagement/{item_id}/actions']);
	});

	it('throws away a prepared reply without marking its comment answered', async () => {
		post.mockResolvedValueOnce(sent);

		expect(await discardPreparedReply('ws', 'c4')).toEqual({ ok: true });
		expect(post).toHaveBeenCalledWith('/engagement/state', {
			body: { workspace_id: 'ws', ids: ['c4'], discard_reply: true }
		});
	});

	it('shows a like at once and takes it back when the network refuses it', async () => {
		vi.useFakeTimers();
		// SAFETY: a change reads only these fields of the comment.
		const item = { id: 'c5', platform: 'x', liked: false, like_count: 2 } as EngagementItem;
		const changes = createCommentChanges(() => ({ actorId: 'user', workspaceId: 'ws' }));
		post.mockResolvedValue({ ...sent, data: { job_id: 'job' } });
		const get = vi
			.spyOn(client, 'GET')
			.mockResolvedValue({ data: { status: 'failed' }, response: new Response() });

		const done = changes.make(item, 'like');
		expect(changes.shown(item)).toMatchObject({ liked: true, like_count: 3 });
		await vi.runAllTimersAsync();
		await done;
		expect(get).toHaveBeenCalledWith('/jobs/{id}', { params: { path: { id: 'job' } } });
		expect(changes.shown(item)).toEqual(item);
		vi.useRealTimers();
	});

	it('reports a failed mark instead of throwing', async () => {
		post.mockRejectedValueOnce(offline);

		expect(await markAnswered('ws', ['c3'], true)).toEqual({ ok: false, error: offline });
	});
});
