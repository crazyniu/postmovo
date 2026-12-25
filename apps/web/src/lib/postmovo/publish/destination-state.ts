// How one network of a post stands: in words, by colour, and where it is there.
import { triesAgain } from '#lib/delivery-outcome.ts';
import { m } from '#lib/paraglide/messages.js';
import { publicationStatusLabel } from '#lib/publication-status.ts';
import { getPlatformName } from '#lib/utils.ts';
import { serverWords } from '../server-words.ts';
import { offNetwork } from './network-deletion.ts';
import {
	awaitsVideoApproval,
	handedOver,
	postedByPerson,
	postTone,
	type PostTone
} from './post-views.ts';
import type { Rendition } from './queue.ts';

interface DestinationState {
	label: string;
	tone: PostTone;
}

export function destinationState(rendition: Rendition): DestinationState {
	const state = triesAgain(rendition) ? 'retrying' : rendition.status;
	if (handedOver(rendition))
		return {
			label: m.postmovo_publish_finish_in({ platform: getPlatformName(rendition.platform) }),
			tone: 'warning'
		};
	if (postedByPerson(rendition))
		return { label: m.postmovo_publish_by_you(), tone: postTone(state) };
	if (awaitsVideoApproval(rendition)) return { label: m.review_pending(), tone: 'warning' };
	return { label: publicationStatusLabel(state), tone: postTone(state) };
}

/** The post on its network; empty while it is not there, or not any more. */
export function liveURL(rendition: Rendition): string {
	if (offNetwork(rendition)) return '';
	return rendition.external_url || rendition.delivery?.external_url || '';
}

/** Why it failed, or what its network left out of a post that is there. */
export function destinationProblem(rendition: Rendition): string {
	return rendition.status === 'failed' || rendition.status === 'published'
		? serverWords(rendition.error_message ?? '')
		: '';
}
