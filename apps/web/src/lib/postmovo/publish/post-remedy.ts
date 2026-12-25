// What gets a post to a network that did not take it. The details, the lists
// and the menu ask here, so none of them offers a try that could post twice.
import { triesAgain } from '#lib/delivery-outcome.ts';
import { deliveryNeedsEdit, deliveryRecoveryAction } from '#lib/delivery-presentation.ts';
import type { Rendition } from './queue.ts';

type Tried = Pick<Rendition, 'status' | 'error_retryable' | 'error_action'> & {
	delivery?: Pick<NonNullable<Rendition['delivery']>, 'recovery_action' | 'error_kind'>;
};

/** Still being found out, or tried again by itself: a person does nothing now. */
export function settlesItself(rendition: Tried): boolean {
	return (
		triesAgain(rendition) ||
		deliveryRecoveryAction(rendition.delivery, rendition.status) === 'reconcile'
	);
}

/** Send the same again, or only after a change; empty where neither helps. */
export function remedyFor(rendition: Tried): 'retry' | 'edit' | '' {
	if (rendition.status !== 'failed' || settlesItself(rendition)) return '';
	const recovery = deliveryRecoveryAction(rendition.delivery, rendition.status);
	if (recovery === 'manual_resolution') return 'edit';
	if (recovery !== 'retry') return '';
	return deliveryNeedsEdit(rendition) ? 'edit' : 'retry';
}
