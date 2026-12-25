import { m } from '#lib/paraglide/messages.js';

export function publicationStatusLabel(status: string): string {
	switch (status) {
		case 'scheduled':
			return m.activity_status_scheduled();
		case 'published':
			return m.activity_status_published();
		case 'failed':
			return m.activity_status_failed();
		case 'publishing':
			return m.activity_status_publishing();
		// PostMovo fork: not stored; a failed channel that is published again by itself.
		case 'retrying':
			return m.app_error_retrying();
		// Not stored either: out on some of its networks, failed on others.
		case 'partly':
			return m.postmovo_status_partly();
		case 'ready':
			return m.common_pending();
		default:
			return m.activity_status_draft();
	}
}
