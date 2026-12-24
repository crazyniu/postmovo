/** `handed`: the network has the post and waits for the person, like a draft in the TikTok inbox. */
export type DeliveryOutcomeBucket = 'succeeded' | 'handed' | 'pending' | 'failed' | 'manual';

export type DeliveryOutcomeInput = {
	status: string;
	error_retryable?: boolean;
	delivery?: {
		state?: string | null;
		recovery_action?: string | null;
	} | null;
};

export type DeliveryOutcomeCounts = Record<DeliveryOutcomeBucket, number>;

/** PostMovo publishes this failed channel again by itself, so it has not ended yet. */
export function triesAgain(rendition: { status?: string; error_retryable?: boolean }): boolean {
	return rendition.status === 'failed' && rendition.error_retryable === true;
}

export function deliveryOutcomeBucket(rendition: DeliveryOutcomeInput): DeliveryOutcomeBucket {
	if (triesAgain(rendition)) return 'pending';
	const state = rendition.delivery?.state || rendition.status;
	if (state === 'live' || state === 'published' || state === 'success') return 'succeeded';
	if (state === 'awaiting_user') return 'handed';
	// PostMovo fork: `reconcile` alone is no problem. PostMovo asks the network
	// itself, and a video that is still processing needs nobody's attention.
	if (
		state === 'ambiguous' ||
		state === 'manual_resolution' ||
		rendition.delivery?.recovery_action === 'manual_resolution'
	) {
		return 'manual';
	}
	if (state === 'rejected' || state === 'failed') return 'failed';
	return 'pending';
}

/** The channel did not get the post and somebody has to do something about it. */
export function needsAttention(rendition: DeliveryOutcomeInput): boolean {
	const bucket = deliveryOutcomeBucket(rendition);
	return bucket === 'failed' || bucket === 'manual';
}

export function deliveryOutcomeSummary(renditions: DeliveryOutcomeInput[]) {
	const counts = {
		succeeded: 0,
		handed: 0,
		pending: 0,
		failed: 0,
		manual: 0
	} satisfies DeliveryOutcomeCounts;
	for (const rendition of renditions) counts[deliveryOutcomeBucket(rendition)] += 1;
	return counts;
}
