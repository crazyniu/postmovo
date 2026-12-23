// PostMovo fork: the Publish queue, as Buffer shows it. Each channel's queued
// posts and its free posting slots, grouped by day in the workspace time zone.
import { z } from 'zod';
import type { components } from '#lib/api/types.js';
import type { ChannelSelection } from './channel-filter.ts';

export type Publication = components['schemas']['PublicationResponse'];
export type Rendition = NonNullable<Publication['renditions']>[number];
export type FreeSlot = { social_account_id: string; at: string };

// The fields the queue reads, so callers and tests pass only what it needs.
type QueueRendition = Pick<Rendition, 'id' | 'status' | 'social_account_id' | 'schedule_override'>;
type QueuePublication<R extends QueueRendition> = {
	id: string;
	scheduled_at?: string;
	renditions?: R[] | null;
};

export type QueuePost<P = Publication, R = Rendition> = {
	kind: 'post';
	key: string;
	at: string;
	publication: P;
	rendition: R;
};
export type QueueSlot = { kind: 'slot'; key: string; at: string; accountId: string };
export type QueueEntry<P = Publication, R = Rendition> = QueuePost<P, R> | QueueSlot;
export type QueueDay<P = Publication, R = Rendition> = { day: string; entries: QueueEntry<P, R>[] };

export type PublishTab = 'queue' | 'drafts' | 'approvals' | 'sent';

// Old List links (?tab=scheduled, published, failed, ?status=published) land
// on the matching Buffer tab.
export function publishTabFromURL(url: { searchParams: Pick<URLSearchParams, 'get'> }): PublishTab {
	const tab = url.searchParams.get('tab') ?? url.searchParams.get('status') ?? '';
	if (tab === 'drafts' || tab === 'draft') return 'drafts';
	if (tab === 'approvals') return 'approvals';
	if (tab === 'sent' || tab === 'published' || tab === 'failed') return 'sent';
	return 'queue';
}

// Buffer's Approvals tab holds drafts sent for approval that are not approved
// yet: waiting for the approver, changed since, or sent back with feedback.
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

export function queueDays<R extends QueueRendition, P extends QueuePublication<R>>(input: {
	publications: readonly P[];
	slots: readonly FreeSlot[];
	timeZone: string;
	/** The channels shown; null shows every channel. */
	channels?: ChannelSelection;
}): QueueDay<P, R>[] {
	const entries: QueueEntry<P, R>[] = [];
	const seen = new Set<string>();
	for (const publication of input.publications) {
		for (const rendition of publication.renditions ?? []) {
			if (rendition.status !== 'scheduled' && rendition.status !== 'publishing') continue;
			if (input.channels && !input.channels.includes(rendition.social_account_id)) continue;
			const at = renditionTime(publication, rendition);
			const key = `${publication.id}:${rendition.id}`;
			if (!at || seen.has(key)) continue;
			seen.add(key);
			entries.push({ kind: 'post', key, at, publication, rendition });
		}
	}
	for (const slot of input.slots) {
		if (input.channels && !input.channels.includes(slot.social_account_id)) continue;
		entries.push({
			kind: 'slot',
			key: `slot:${slot.social_account_id}:${slot.at}`,
			at: slot.at,
			accountId: slot.social_account_id
		});
	}
	entries.sort(
		(left, right) =>
			Date.parse(left.at) - Date.parse(right.at) ||
			// A post sorts before a free slot at the same minute.
			(left.kind === right.kind ? 0 : left.kind === 'post' ? -1 : 1)
	);
	const days: QueueDay<P, R>[] = [];
	for (const entry of entries) {
		const day = dayInZone(entry.at, input.timeZone);
		const last = days.at(-1);
		if (last?.day === day) last.entries.push(entry);
		else days.push({ day, entries: [entry] });
	}
	return days;
}

// The other destinations of a post and when each goes out, for "Also on …".
export function otherDestinations(publication: Publication, rendition: Rendition): Rendition[] {
	return (publication.renditions ?? []).filter(
		(other) => other.social_account_id !== rendition.social_account_id
	);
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
	slot: Pick<QueueSlot, 'at' | 'accountId'>,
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

export interface FreeTime {
	at: string;
	/** Every channel free at that time, in the queue's order. */
	accountIds: string[];
}

/** The open times across the days, one entry per time with all its free channels. */
export function freeTimesOf<P, R>(days: readonly QueueDay<P, R>[]): FreeTime[] {
	const times = new Map<string, FreeTime>();
	for (const day of days) {
		for (const entry of day.entries) {
			if (entry.kind !== 'slot') continue;
			const time = times.get(entry.at);
			if (time) time.accountIds.push(entry.accountId);
			else times.set(entry.at, { at: entry.at, accountIds: [entry.accountId] });
		}
	}
	return [...times.values()];
}
