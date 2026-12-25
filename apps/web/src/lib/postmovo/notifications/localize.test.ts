import { describe, expect, it } from 'vitest';
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';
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

	it('opens the panel of a channel that needs reconnecting and keeps other actions', () => {
		const retry = { label: 'Retry', operation: 'retry_failed_publication', target_id: 'p1' };
		const result = localizeNotification(
			notification({
				type: 'account_needs_attention',
				title: 'Connected account needs attention',
				href: '/settings?tab=channels',
				payload_json: JSON.stringify({ account_id: 'a1' }),
				actions: [{ label: 'Reconnect account', href: '/settings?tab=channels' }, retry]
			})
		);
		const href = '/connections?account_id=a1';
		expect(result.href).toBe(href);
		expect(result.actions).toEqual([{ label: 'Reconnect channel', href }, retry]);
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
		expect(result.href).toBe('/community/mentions');
		expect(result.actions).toEqual([
			{ label: 'Open Inbox', href: '/community/mentions', kind: 'primary' }
		]);
	});

	it('opens a comment, and a reply that failed, on their post', () => {
		const href = '/community?item=e1';
		const open = (patch: Partial<Notification>) =>
			localizeNotification(notification({ href, ...patch })).href;
		const facts = { engagement_id: 'e1', rendition_id: 'r1', publication_id: 'p1' };
		const comment = { type: 'new_engagement', title: 'New engagement' };
		expect(open({ ...comment, payload_json: JSON.stringify(facts) })).toBe(
			'/community?post=r1&publication=p1'
		);
		expect(
			open({ type: 'reply_failed', title: 'Reply failed', payload_json: JSON.stringify(facts) })
		).toBe('/community?post=r1&publication=p1');
		expect(open(comment)).toBe('/community');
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

	it('says the other events from their facts and keeps their page', () => {
		const said = (type: string, facts: Record<string, string | string[] | boolean>) => {
			const href = '/somewhere?id=1';
			const {
				title,
				body,
				actions,
				href: opens
			} = localizeNotification(
				notification({
					type,
					title: 'What the server stored',
					href,
					actions: [{ label: 'Open', href, kind: 'primary' }],
					payload_json: JSON.stringify(facts)
				})
			);
			expect([opens, actions?.[0]?.href]).toEqual([href, href]);
			return [title, body, actions?.[0]?.label];
		};
		expect(said('post_review', { state: 'pending', review_id: 'r1' })).toEqual([
			'Post ready for your review',
			'Approve it or ask for changes.',
			'Review now'
		]);
		expect(
			said('post_review', { state: 'pending', actor_name: 'Mia', text: 'Opening day' })[1]
		).toBe('Mia: Opening day');
		expect(said('post_review', { state: 'changes_requested', text: 'New price' })[1]).toBe(
			'New price'
		);
		expect(said('post_review', { state: 'pending', review_ids: ['r1', 'r2'] })[0]).toBe(
			'2 posts ready for your review'
		);
		expect(
			said('post_review', { state: 'approved', review_ids: ['r1', 'r2'], actor_name: 'Mia' })
		).toEqual([
			'2 posts approved',
			'Mia approved them. They’re scheduled and go out by themselves.',
			'View posts'
		]);
		expect(said('post_review', { state: 'approved', scheduled: true })[1]).toBe(
			'It’s scheduled and goes out by itself.'
		);
		expect(said('post_review', { state: 'approved' })[1]).toBe(
			'It isn’t scheduled yet. Open it to schedule or publish it.'
		);
		expect(said('post_review', { state: 'changes_requested' })[0]).toBe('Changes requested');
		expect(said('post_review', { state: 'youtube_video' })).toEqual([
			m.postmovo_notice_video(),
			m.postmovo_notice_video_body(),
			m.postmovo_notice_video_open()
		]);
		expect(said('post_review', { state: 'youtube_video', due: true })[1]).toBe(
			m.postmovo_notice_video_due()
		);
		expect(said('post_review', { state: 'youtube_reply' })).toEqual([
			m.postmovo_notice_prepared(),
			m.postmovo_notice_prepared_body(),
			m.postmovo_notice_prepared_open()
		]);
		expect(said('free_slots', { count: '1' })[0]).toBe('A free slot tomorrow');
		expect(said('free_slots', { count: '3' })[0]).toBe('3 free slots tomorrow');
		expect(said('post_reminder', { provider: 'youtube', text: 'Opening day' })).toEqual([
			'Your turn on YouTube',
			'Opening day',
			'Open post'
		]);
		expect(said('webhook_failing', { url: 'https://hooks.example.com/in?key=1' })[1]).toContain(
			' to hooks.example.com several times'
		);
		expect(
			said('webhook_failing', { url: 'https://hooks.example.com/in', state: 'paused' })[0]
		).toBe('Webhook paused');
		expect(said('workspace_invite', { workspace_name: 'Studio' })).toEqual([
			'Workspace invitation',
			'You were invited to Studio.',
			'View invitation'
		]);
	});

	it('leaves a notification it has no words for untouched', () => {
		const invite = notification({ type: 'workspace_invite', title: 'Publication needs attention' });
		expect(localizeNotification(invite)).toBe(invite);
		const unknown = notification({ title: 'Something new' });
		expect(localizeNotification(unknown)).toBe(unknown);
	});
});
