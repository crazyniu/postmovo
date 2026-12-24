// What a post's destinations say about when they go out, in the workspace's time
// zone, and what a list of posts shows of them.
import { z } from 'zod';
import type { components } from '#lib/api/types.js';

export type Publication = components['schemas']['PublicationResponse'];
export type Rendition = NonNullable<Publication['renditions']>[number];

// A draft sent for approval that is not approved yet: waiting for the approver, changed since, or sent back with feedback.
export function awaitsApproval(publication: { review_state?: string }): boolean {
	return (
		publication.review_state === 'pending' ||
		publication.review_state === 'needs_review' ||
		publication.review_state === 'changes_requested'
	);
}

// When one destination goes out: its own time, else the post's.
export function renditionTime(
	publication: { scheduled_at?: string },
	rendition: { schedule_override?: string }
): string {
	return rendition.schedule_override || publication.scheduled_at || '';
}

// When one destination went out. A post's destinations can go out on different
// days, so the post's own time only stands in where the destination has none.
export function renditionSentTime(
	publication: { scheduled_at?: string; actual_run_at?: string },
	rendition: { schedule_override?: string; published_at?: string }
): string {
	return (
		rendition.published_at ||
		rendition.schedule_override ||
		publication.actual_run_at ||
		publication.scheduled_at ||
		''
	);
}

const dayFormatters = new Map<string, Intl.DateTimeFormat>();

// The calendar day of an instant in a time zone, as YYYY-MM-DD.
export function dayInZone(at: string | Date, timeZone: string): string {
	let format = dayFormatters.get(timeZone);
	if (!format) {
		format = new Intl.DateTimeFormat('en-CA', {
			timeZone,
			year: 'numeric',
			month: '2-digit',
			day: '2-digit'
		});
		dayFormatters.set(timeZone, format);
	}
	return format.format(new Date(at));
}

// The wall-clock time of an instant in a time zone, as HH:MM, for the composer.
export function timeInZone(at: string, timeZone: string): string {
	const parts = new Intl.DateTimeFormat('en-GB', {
		timeZone,
		hour: '2-digit',
		minute: '2-digit',
		hourCycle: 'h23'
	}).formatToParts(new Date(at));
	const part = (type: string) => parts.find((item) => item.type === type)?.value ?? '00';
	return `${part('hour')}:${part('minute')}`;
}

// The AI app that created a post through MCP, recorded by the server.
export function createdWith(
	publication: Pick<Publication, 'creation_source' | 'metadata'>
): string {
	if (publication.creation_source !== 'mcp') return '';
	const value = z.string().safeParse(publication.metadata?.postmovo_created_with);
	return value.success ? value.data.trim() : '';
}

// The composer link for a moment and, when one is chosen, its channel. The
// composer reads the day and time in the workspace's time zone, whatever zone
// the page shows.
export function newPostHref(
	slot: { at: string; accountId: string },
	workspaceZone: string
): string {
	const params = new URLSearchParams({
		date: dayInZone(slot.at, workspaceZone),
		time: timeInZone(slot.at, workspaceZone)
	});
	if (slot.accountId) params.set('account_ids', slot.accountId);
	return `/?${params.toString()}`;
}

// The text one channel posts: its own version, else the shared post.
export function postText(
	publication: Pick<Publication, 'source_text' | 'segments' | 'title'>,
	rendition?: Pick<Rendition, 'body' | 'segments'>
): string {
	const own =
		rendition?.body?.trim() ||
		rendition?.segments?.find((segment) => segment.body?.trim())?.body?.trim();
	if (own) return own;
	return (
		publication.source_text.trim() ||
		publication.segments?.find((segment) => segment.body.trim())?.body.trim() ||
		publication.title.trim()
	);
}

// The post's video, if it has one, even before its poster frame exists.
export function postVideo(publication: Publication) {
	return [
		...(publication.media ?? []),
		...(publication.segments ?? []).flatMap((segment) => segment.media ?? []),
		...(publication.renditions ?? []).flatMap((rendition) => rendition.media ?? [])
	].find((item) => item.mime_type?.startsWith('video/'));
}
