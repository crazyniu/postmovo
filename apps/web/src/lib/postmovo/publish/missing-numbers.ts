// PostMovo fork: why a sent post has no numbers on one of its channels, in the
// words of someone who wants to know what to do about it.
import type { PublicationAnalytics } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import { getPlatformName } from '#lib/utils.ts';
import { offNetwork } from './network-deletion.ts';
import type { Rendition } from './queue.ts';

export type ChannelReport = NonNullable<PublicationAnalytics['renditions']>[number];

export interface MissingNumbers {
	text: string;
	/** Connecting the channel again brings the numbers back. */
	reconnect: boolean;
}

// The network was never asked: PostMovo has no access of its own to it.
const noAccess = ['feature_disabled', 'provider_readiness_blocked'];

/** No numbers will ever come from this channel for the post. */
export function givesNoNumbers(report: Pick<ChannelReport, 'status' | 'error_code'> | undefined) {
	return (
		report?.status === 'unsupported' ||
		(report?.status === 'permission_required' && noAccess.includes(report.error_code ?? ''))
	);
}

/** Null when the numbers are there, still being read, or the channel says why already. */
export function missingNumbers(
	rendition: Pick<Rendition, 'platform' | 'delivery_mode' | 'network_deletion'>,
	channel: string,
	report: Pick<ChannelReport, 'status' | 'error_code' | 'metrics' | 'collected_at'> | undefined
): MissingNumbers | null {
	const because = (text: string, reconnect = false) => ({ text, reconnect });
	const network = getPlatformName(rendition.platform);
	if (offNetwork(rendition)) return null;
	if (rendition.delivery_mode === 'reminder') return because(m.postmovo_numbers_by_you());
	if (!report) return null;
	const hasNumbers = Object.keys(report.metrics ?? {}).length > 0;
	if (report.error_code === 'post_not_public') {
		return because(m.postmovo_numbers_not_public({ network }));
	}
	if (givesNoNumbers(report)) return because(m.postmovo_numbers_none({ network }));
	switch (report.status) {
		case 'ok':
			return hasNumbers ? null : because(m.postmovo_post_no_numbers());
		case 'permission_required':
			return because(m.postmovo_insights_take_reconnect({ channel }), true);
		case 'not_found':
			// A post that was never read may only be too new for its network to find.
			return because(
				report.collected_at ? m.postmovo_off_network({ network }) : m.postmovo_post_no_numbers()
			);
		case 'rate_limited':
		case 'failed':
			// The last numbers stay on screen with their time.
			return hasNumbers ? null : because(m.postmovo_numbers_later());
		default:
			return hasNumbers ? null : because(m.postmovo_numbers_first());
	}
}
