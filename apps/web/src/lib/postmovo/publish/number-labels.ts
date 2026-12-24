// PostMovo fork: each post number's name, icon and form, the same on the
// cards, in the table and in the post's details.
import {
	Bookmark,
	Clock,
	Eye,
	Heart,
	Megaphone,
	MessageCircle,
	MousePointerClick,
	Percent,
	Pin,
	Play,
	Share2,
	Timer,
	UserPlus,
	Users
} from '@lucide/svelte';
import { getLocaleTag } from '#lib/i18n.ts';
import { formatVideoDuration } from '#lib/media-presentation.ts';
import { m } from '#lib/paraglide/messages.js';
import { formatWatchTime } from '../watch-time.ts';
import type { NumberKey, PostNumbers } from './post-numbers.ts';

export const numberLabels = {
	seen: { label: m.analytics_views, icon: Eye },
	views: { label: m.analytics_views, icon: Eye },
	impressions: { label: m.analytics_impressions, icon: Megaphone },
	reach: { label: m.common_reach, icon: Users },
	videoViews: { label: m.analytics_video_views, icon: Play },
	watchTime: { label: m.analytics_watch_time, icon: Clock },
	viewDuration: { label: m.analytics_average_view_duration, icon: Timer },
	viewedPart: { label: m.analytics_average_view_percentage, icon: Percent },
	likes: { label: m.analytics_likes, icon: Heart },
	comments: { label: m.common_comments, icon: MessageCircle },
	shares: { label: m.common_shares, icon: Share2 },
	saves: { label: m.analytics_saves, icon: Bookmark },
	clicks: { label: m.common_clicks, icon: MousePointerClick },
	pinClicks: { label: m.analytics_pin_clicks, icon: Pin },
	subscribers: { label: m.analytics_subscribers_gained, icon: UserPlus }
} satisfies Record<NumberKey, { label: () => string; icon: typeof Eye }>;

/** A number's name. How often a post was seen goes by the word its networks use. */
export function numberLabel(numbers: PostNumbers, key: NumberKey): string {
	const impressionsOnly = numbers.views === undefined && numbers.impressions !== undefined;
	return numberLabels[key === 'seen' && impressionsOnly ? 'impressions' : key].label();
}

/** A number in short form, or a dash while no network reported it. */
export function shortNumber(numbers: PostNumbers | undefined, key: NumberKey): string {
	const value = numbers?.[key];
	if (value === undefined) return '–';
	return new Intl.NumberFormat(getLocaleTag(), { notation: 'compact' }).format(value);
}

export function formatShare(share: number): string {
	return new Intl.NumberFormat(getLocaleTag(), {
		style: 'percent',
		maximumFractionDigits: 1
	}).format(share);
}

/** A number as a post's details write it: to the last view below a million. */
export function detailNumber(numbers: PostNumbers, key: NumberKey): string {
	const value = numbers[key];
	if (value === undefined) return '–';
	if (key === 'watchTime') return formatWatchTime(value);
	if (key === 'viewDuration') return value > 0 ? formatVideoDuration(value) : '0:00';
	if (key === 'viewedPart') return formatShare(value / 10_000);
	return value < 1_000_000
		? new Intl.NumberFormat(getLocaleTag()).format(value)
		: shortNumber(numbers, key);
}
