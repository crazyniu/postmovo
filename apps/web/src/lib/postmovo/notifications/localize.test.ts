import { describe, expect, it } from 'vitest';
import type { components } from '#lib/api/types.js';
import { localizeNotification } from './localize.ts';

type Notification = components['schemas']['UserNotification'];

function notification(patch: Partial<Notification>): Notification {
	return {
		id: 'n1',
		type: 'publish_failed',
		title: 'Publication needs attention',
		body: 'One or more destinations could not publish.',
		href: '/publications?publication=p%201',
		payload_json: '{}',
		created_at: '2026-12-18T02:11:00Z',
		user_id: 'u1',
		workspace_id: 'w1',
		actions: [{ label: 'View results', href: '/publications?publication=p%201', kind: 'primary' }],
		...patch
	};
}

describe('localizeNotification', () => {
	it('points a post outcome at the post and names it a post', () => {
		const result = localizeNotification(notification({}));
		expect(result.href).toBe('/publications/p%201');
		expect(result.title).toBe('Post needs attention');
		expect(result.actions).toEqual([
			{ label: 'View post', href: '/publications/p%201', kind: 'primary' }
		]);
	});

	it('sends a channel that needs reconnecting to Settings › Channels and keeps other actions', () => {
		const retry = { label: 'Retry', operation: 'retry_failed_publication', target_id: 'p1' };
		const result = localizeNotification(
			notification({
				type: 'account_needs_attention',
				title: 'Connected account needs attention',
				href: '/settings?tab=channels',
				actions: [{ label: 'Reconnect account', href: '/settings?tab=channels' }, retry]
			})
		);
		expect(result.href).toBe('/settings?tab=channels');
		expect(result.actions).toEqual([
			{ label: 'Reconnect channel', href: '/settings?tab=channels' },
			retry
		]);
	});

	it('opens a mention on the Mentions tab', () => {
		const href = '/inbox/engagement?item=e1';
		const result = localizeNotification(
			notification({
				type: 'new_engagement',
				title: 'New mention',
				href,
				actions: [{ label: 'Open item', href, kind: 'primary' }]
			})
		);
		expect(result.href).toBe('/community?tab=mentions');
		expect(result.actions).toEqual([
			{ label: 'Open Community', href: '/community?tab=mentions', kind: 'primary' }
		]);
	});

	it('names the channel, the person and the destinations the server recorded', () => {
		const body = (patch: Partial<Notification>) => localizeNotification(notification(patch)).body;
		expect(
			body({ payload_json: JSON.stringify({ failed_destinations: ['Instagram @a', 'X @b'] }) })
		).toBe('It could not be published to Instagram @a and X @b.');
		expect(
			body({
				type: 'account_needs_attention',
				title: 'Connected account needs attention',
				payload_json: JSON.stringify({ provider: 'youtube', account_label: '@a' })
			})
		).toBe('YouTube @a stops publishing until you reconnect it.');
		expect(
			body({
				type: 'new_engagement',
				title: 'New mention',
				payload_json: JSON.stringify({ provider: 'threads', author_name: '@c' })
			})
		).toBe('@c mentioned you on Threads.');
	});

	it('keeps the general sentence when the facts are missing or unreadable', () => {
		for (const payload_json of ['{}', 'null', '', JSON.stringify({ failed_destinations: null })]) {
			expect(localizeNotification(notification({ payload_json })).body).toBe(
				'One or more channels could not publish it.'
			);
		}
	});

	it('leaves a notification it has no words for untouched', () => {
		const invite = notification({ type: 'workspace_invite', title: 'Publication needs attention' });
		expect(localizeNotification(invite)).toBe(invite);
		const unknown = notification({ title: 'Something new' });
		expect(localizeNotification(unknown)).toBe(unknown);
	});
});
