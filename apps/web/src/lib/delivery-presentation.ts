import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';

export type {
	DeliveryOutcomeBucket,
	DeliveryOutcomeCounts,
	DeliveryOutcomeInput
} from './delivery-outcome';
export { deliveryOutcomeBucket, deliveryOutcomeSummary } from './delivery-outcome';

export type DeliveryRecoveryAction =
	components['schemas']['ProviderDeliveryResponse']['recovery_action'];

export type DeliveryPresentation = {
	state?: string;
	recovery_action?: DeliveryRecoveryAction;
};

export function deliveryStateLabel(state: string) {
	if (state === 'queued') return m.common_queued();
	if (state === 'submitted') return m.publication_delivery_submitted();
	if (state === 'awaiting_user') return m.publication_delivery_awaiting_user();
	if (state === 'processing') return m.activity_status_processing();
	if (state === 'provider_scheduled') return m.publication_delivery_provider_scheduled();
	if (state === 'rejected') return m.publication_delivery_rejected();
	if (state === 'ambiguous') return m.publication_delivery_ambiguous();
	if (state === 'manual_resolution') return m.publication_delivery_manual_resolution();
	if (state === 'live' || state === 'published' || state === 'success')
		return m.activity_status_published();
	if (state === 'publishing') return m.activity_status_publishing();
	if (state === 'retrying') return m.app_error_retrying();
	if (state === 'failed') return m.activity_status_failed();
	if (state === 'scheduled') return m.activity_status_scheduled();
	if (state === 'draft') return m.activity_status_draft();
	if (state === 'skipped') return m.activity_destination_skipped();
	return state || m.common_pending();
}

export function deliveryRecoveryAction(
	delivery: DeliveryPresentation | undefined,
	renditionStatus: string
): DeliveryRecoveryAction {
	// PostMovo fork: a failed channel without a delivery was stopped before anything
	// was sent (an ended sign-in, a network out of reach), so it can go out again.
	if (!delivery || delivery.recovery_action === 'retry') {
		return renditionStatus === 'failed' ? 'retry' : 'none';
	}
	if (delivery.recovery_action === 'reconcile') return 'reconcile';
	if (delivery.recovery_action === 'manual_resolution') return 'manual_resolution';
	return 'none';
}

/** The network refused the post for its content: sending the same again cannot pass. */
export function deliveryNeedsEdit(rendition: {
	error_action?: string;
	delivery?: { error_kind?: string };
}): boolean {
	return rendition.error_action === 'edit' || rendition.delivery?.error_kind === 'validation';
}

/**
 * PostMovo fork: the post for the channels that did not get it, to edit and send
 * again. A copy of the whole post would publish a second time on the others.
 * `renditionId` is the channel the person chose, also when its outcome is unknown.
 */
export function unsentPart<
	Rendition extends { id: string; status: string; delivery?: DeliveryPresentation },
	Post extends { renditions?: Rendition[] | null }
>(post: Post, renditionId: string): Post {
	return {
		...post,
		renditions: (post.renditions ?? []).filter(
			({ id, delivery, status }) =>
				id === renditionId || deliveryRecoveryAction(delivery, status) === 'retry'
		)
	};
}

export function deliveryStatusClass(state: string) {
	if (state === 'live' || state === 'published' || state === 'success') {
		return 'text-success-foreground';
	}
	if (state === 'rejected' || state === 'failed' || state === 'manual_resolution') {
		return 'text-destructive';
	}
	if (
		state === 'queued' ||
		state === 'submitted' ||
		state === 'processing' ||
		state === 'awaiting_user'
	) {
		return 'text-info-foreground';
	}
	return 'text-muted-foreground';
}
