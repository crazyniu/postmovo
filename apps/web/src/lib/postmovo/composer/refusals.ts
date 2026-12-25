// Why the networks refused a post, for the draft that is made from it to mend it.
// Only in memory: it matters right away, and a reload starts from the draft alone.
import { deliveryNeedsEdit } from '#lib/delivery-presentation.ts';
import { serverWords } from '../server-words.ts';

interface RefusedPost {
	renditions?:
		| readonly {
				social_account_id: string;
				error_message?: string;
				error_action?: string;
				delivery?: { error_kind?: string };
		  }[]
		| null;
}

/** By account. */
export type Refusals = Readonly<Record<string, string>>;

const refusals = new Map<string, Refusals>();

export function rememberRefusals(draftId: string, post: RefusedPost): void {
	const said = (post.renditions ?? [])
		.filter((rendition) => rendition.error_message && deliveryNeedsEdit(rendition))
		.map((rendition) => [rendition.social_account_id, serverWords(rendition.error_message ?? '')]);
	if (said.length) refusals.set(draftId, Object.fromEntries(said));
}

export function refusalsOf(draftId: string | undefined): Refusals {
	return refusals.get(draftId ?? '') ?? {};
}
