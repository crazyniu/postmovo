// Where a post stands, as the Posts page and the calendar filter by it. A post
// can stand in several places at once: out on one network and still to come on
// another, or planned and waiting for a person's approval.
import { triesAgain } from '#lib/delivery-outcome.ts';
import { awaitsVideoApproval } from './post-views.ts';
import { awaitsApproval } from './queue.ts';

export const postStatuses = [
	'draft',
	'approval',
	'scheduled',
	'published',
	'partly',
	'failed'
] as const;
export type PostStatus = (typeof postStatuses)[number];

interface StatedDestination {
	status?: string;
	error_retryable?: boolean;
	awaiting_approval?: boolean;
}
interface StatedPost<Destination extends StatedDestination> {
	status?: string;
	scheduled_at?: string;
	review_state?: string;
	failure_dismissed_at?: string;
	renditions?: readonly Destination[] | null;
}

export function isDraft(post: { status?: string; scheduled_at?: string }): boolean {
	return post.status === 'draft' || (post.status === 'ready' && !post.scheduled_at);
}

/** Every state a post is in, on the destinations the page looks at. */
export function postStates<Destination extends StatedDestination>(
	post: StatedPost<Destination>,
	shown: (destination: Destination) => boolean = () => true
): ReadonlySet<PostStatus> {
	const states = new Set<PostStatus>();
	if (isDraft(post)) {
		states.add('draft');
		if (awaitsApproval(post)) states.add('approval');
		return states;
	}
	const destinations = (post.renditions ?? []).filter(shown);
	const refused = destinations.some((item) => item.status === 'failed' && !triesAgain(item));
	if (refused && destinations.some((item) => item.status === 'published')) states.add('partly');
	for (const destination of destinations) {
		if (destination.status === 'published') states.add('published');
		else if (destination.status !== 'failed' || triesAgain(destination)) states.add('scheduled');
		else if (!post.failure_dismissed_at) states.add('failed');
		if (awaitsVideoApproval(destination)) states.add('approval');
	}
	if (!states.size && !post.renditions?.length) {
		if (post.status === 'published' || post.status === 'failed') states.add(post.status);
		else states.add('scheduled');
	}
	return states;
}

// Addresses from before the status filter: the tabs of the list, and the
// calendar's own choice.
const olderNames = new Map<string, readonly PostStatus[]>([
	['queue', ['scheduled']],
	['queued', ['scheduled']],
	['drafts', ['draft']],
	['approvals', ['approval']],
	['sent', ['published', 'failed']]
]);

const known = (value: string): value is PostStatus =>
	postStatuses.some((status) => status === value);

/** The states the address asks for; none means every post. */
export function statusesFromURL(url: { searchParams: Pick<URLSearchParams, 'get'> }): PostStatus[] {
	const named =
		url.searchParams.get('status') ??
		url.searchParams.get('tab') ??
		url.searchParams.get('posts') ??
		'';
	const chosen = named
		.split(',')
		.flatMap((value) => olderNames.get(value) ?? (known(value) ? [value] : []));
	return postStatuses.filter((status) => chosen.includes(status));
}
