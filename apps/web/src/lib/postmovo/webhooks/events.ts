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
