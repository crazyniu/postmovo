// PostMovo fork: approving a post also schedules it, as in Buffer: at its planned
// time, or in its channels' next free queue slots. The server decides; this says it
// on the button before and in words after.
import type { PublicationReview } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
import { serverWords } from '#lib/postmovo/server-words.ts';
import { renditionTime } from './queue.ts';
import { publishTimeZone } from './view-zone.svelte.ts';

interface PlannedPost {
	scheduled_at?: string;
	renditions?: { schedule_override?: string }[] | null;
}

/** Whether the post and all its channels still have their planned times ahead. */
export function keepsItsTime(post: PlannedPost, now = Date.now()): boolean {
	const ahead = (at: string) => Date.parse(at) > now;
	return (
		ahead(post.scheduled_at ?? '') &&
		(post.renditions ?? []).every((rendition) => ahead(renditionTime(post, rendition)))
	);
}

export function approveLabel(post: PlannedPost): string {
	return keepsItsTime(post) ? m.review_approve() : m.review_approve_queue();
}

/** What became of the post somebody just approved. */
export function approvedWords(review: Pick<PublicationReview, 'scheduled_at' | 'problem'>): string {
	if (review.problem) return m.review_approved_held({ reason: serverWords(review.problem) });
	if (!review.scheduled_at) return m.review_approved();
	const time = new Date(review.scheduled_at).toLocaleString(timeLocale(), {
		dateStyle: 'medium',
		timeStyle: 'short',
		timeZone: publishTimeZone()
	});
	return m.review_approved_for({ time });
}
