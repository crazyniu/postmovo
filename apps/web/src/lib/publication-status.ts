import { m } from '#lib/paraglide/messages.js';

export type PublicationStatusTone = 'secondary' | 'info' | 'success' | 'destructive';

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
		case 'ready':
			return m.common_pending();
		default:
			return m.activity_status_draft();
	}
}

export function publicationStatusTone(status: string): PublicationStatusTone {
	switch (status) {
		case 'published':
			return 'success';
		case 'failed':
			return 'destructive';
		case 'publishing':
		case 'retrying':
		case 'ready':
			return 'info';
		default:
			return 'secondary';
	}
}

export function publicationStatusTextClass(status: string): string {
	switch (status) {
		case 'scheduled':
			return 'text-warning-foreground';
		case 'publishing':
		case 'ready':
			return 'text-info-foreground';
		case 'published':
			return 'text-success-foreground';
		case 'failed':
			return 'text-destructive';
		default:
			return 'text-muted-foreground';
	}
}
