import { expect, it } from 'vitest';
import { eventGroups } from './events.ts';

it('groups events by what they are about, and keeps new ones', () => {
	expect(
		eventGroups([
			'post.scheduled',
			'connection.completed',
			'post.failed',
			'channel.disconnected',
			'comment.received',
			'plan.changed'
		]).map(({ id, events }) => [id, events])
	).toEqual([
		['posts', ['post.scheduled', 'post.failed']],
		['connections', ['connection.completed', 'channel.disconnected']],
		['comments', ['comment.received']],
		['other', ['plan.changed']]
	]);
});
