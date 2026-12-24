// PostMovo fork: what each webhook event means, for the endpoint editor.
import { m } from '#lib/paraglide/messages.js';

export function eventDescription(event: string): string {
	switch (event) {
		case 'post.scheduled':
			return m.postmovo_webhooks_event_scheduled();
		case 'post.published':
			return m.postmovo_webhooks_event_published();
		case 'post.failed':
			return m.postmovo_webhooks_event_failed();
		case 'post.cancelled':
			return m.postmovo_webhooks_event_cancelled();
		case 'post.partial':
			return m.postmovo_webhooks_event_partial();
		case 'connection.completed':
			return m.postmovo_webhooks_event_connection();
		case 'account.connected':
			return m.postmovo_webhooks_event_account_connected();
		case 'channel.disconnected':
			return m.postmovo_webhooks_event_disconnected();
		case 'comment.received':
			return m.postmovo_webhooks_event_comment();
	}
	return '';
}

export interface EventGroup {
	id: string;
	label: string;
	events: string[];
}

/** The events the server offers, under what they are about. */
export function eventGroups(events: readonly string[]): EventGroup[] {
	const groups: EventGroup[] = [
		{ id: 'posts', label: m.common_posts(), events: [] },
		{ id: 'connections', label: m.postmovo_nav_connections(), events: [] },
		{ id: 'comments', label: m.common_comments(), events: [] },
		{ id: 'other', label: m.video_editor_media_filter_other(), events: [] }
	];
	for (const event of events) {
		const subject = event.split('.')[0] ?? '';
		const id =
			subject === 'post'
				? 'posts'
				: ['connection', 'account', 'channel'].includes(subject)
					? 'connections'
					: subject === 'comment'
						? 'comments'
						: 'other';
		groups.find((group) => group.id === id)?.events.push(event);
	}
	return groups.filter((group) => group.events.length > 0);
}
