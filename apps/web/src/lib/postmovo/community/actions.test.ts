import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { client } from '#lib/api/client.ts';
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

	it('reports a failed mark instead of throwing', async () => {
		post.mockRejectedValueOnce(offline);

		expect(await markAnswered('ws', ['c3'], true)).toEqual({ ok: false, error: offline });
	});
});
