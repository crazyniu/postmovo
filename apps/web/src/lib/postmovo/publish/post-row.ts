// What the Posts page says about one post: its accounts, its state in a word
// with a colour, its date, and what went wrong or stands in its way.
import type { SocialAccount } from '#lib/api/client.ts';
import { triesAgain } from '#lib/delivery-outcome.ts';
import { m } from '#lib/paraglide/messages.js';
import { publicationStatusLabel } from '#lib/publication-status.ts';
import { getPlatformName } from '#lib/utils.ts';
import { serverWords } from '../server-words.ts';
import { channelNeedsReconnect } from '../shell.ts';
import { renditionChannel } from './channel-name.ts';
import { destinationProblem, destinationState, liveURL } from './destination-state.ts';
import { offNetworkStatus } from './network-deletion.ts';
import {
	awaitsVideoApproval,
	handedOver,
	postDate,
	postedByPerson,
	postTone,
	type PostRow
} from './post-views.ts';
import { awaitsApproval, type Publication, type Rendition } from './queue.ts';

interface RowContext {
	accountByID: ReadonlyMap<string, SocialAccount>;
	paused: ReadonlySet<string>;
}

function reviewWords(post: Publication): string {
	if (post.review_state === 'changes_requested') return m.review_changes_requested();
	return post.review_state === 'pending' ? m.review_pending() : m.review_needs_review();
}

/** `entry` narrows the row to some of the post's destinations, as one calendar entry is. */
export function postRow(
	post: Publication,
	{ accountByID, paused }: RowContext,
	entry?: readonly Rendition[]
): PostRow<Publication> {
	const all = post.renditions ?? [];
	const renditions = entry?.length ? entry : all;
	const accounts = new Map(renditions.map((item) => [item.social_account_id, item]));
	const channels = [...accounts].map(([id, item]) => ({
		id,
		platform: item.platform,
		...renditionChannel(item, accountByID.get(id)),
		url: liveURL(item),
		status: destinationState(item).label,
		problem: destinationProblem(item)
	}));
	const failures = renditions.filter((item) => item.status === 'failed');
	const failure = failures.find((item) => !triesAgain(item)) ?? failures[0];
	const reason = serverWords(failure?.error_message ?? '');
	const retrying = Boolean(failure && triesAgain(failure));

	let state = post.status;
	if (failure) {
		const out = renditions.some((item) => item.status === 'published');
		state = retrying ? 'retrying' : out ? 'partly' : 'failed';
	} else if (renditions.length < all.length) {
		const shared = renditions[0]?.status;
		if (
			(shared === 'published' || shared === 'scheduled') &&
			renditions.every((item) => item.status === shared)
		)
			state = shared;
	}
	const planned = state === 'scheduled';
	const row = { publication: post, channels, at: postDate(post), error: '', warning: '' };

	if (failure)
		return {
			...row,
			status: publicationStatusLabel(state),
			tone: postTone(state),
			error: retrying ? '' : reason,
			warning: retrying ? reason : ''
		};
	if (post.status === 'draft' && awaitsApproval(post))
		return { ...row, status: reviewWords(post), tone: 'warning' };
	const handed = renditions.find(handedOver);
	if (handed)
		return {
			...row,
			status: m.postmovo_publish_finish_in({ platform: getPlatformName(handed.platform) }),
			tone: 'warning'
		};
	let warning = '';
	if (planned) {
		const has = (test: (accountId: string) => boolean) => [...accounts.keys()].some(test);
		if (
			has((id) => {
				const account = accountByID.get(id);
				return account !== undefined && channelNeedsReconnect(account);
			})
		)
			warning = m.postmovo_publish_reconnect_warning();
		else if (has((id) => paused.has(id))) warning = m.postmovo_queue_paused_chip();
	}
	if (renditions.some(awaitsVideoApproval))
		return { ...row, status: m.review_pending(), tone: 'warning', warning };
	if (planned && renditions.length && renditions.every(postedByPerson))
		return { ...row, status: m.postmovo_publish_by_you(), tone: postTone(state), warning };
	// Deleted from its network: the post stays on the list, marked so.
	const off = state === 'published' ? offNetworkStatus([...renditions]) : '';
	// It is out, but its network left out the cover, the captions or the playlist.
	if (state === 'published' && !off)
		warning = serverWords(renditions.find((item) => item.error_message)?.error_message ?? '');
	return {
		...row,
		status: off || publicationStatusLabel(state),
		tone: off ? 'secondary' : postTone(state),
		warning
	};
}
