// PostMovo fork: each post number's name and icon, the same on the cards, in
// the table and in the post's details.
import {
	Bookmark,
	Eye,
	Heart,
	Megaphone,
	MessageCircle,
	MousePointerClick,
	Share2,
	Users
} from '@lucide/svelte';
import { getLocaleTag } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import type { NumberKey, PostNumbers } from './post-numbers.ts';

export const numberLabels = {
	views: { label: m.analytics_views, icon: Eye },
	impressions: { label: m.analytics_impressions, icon: Megaphone },
	reach: { label: m.common_reach, icon: Users },
	likes: { label: m.analytics_likes, icon: Heart },
	comments: { label: m.common_comments, icon: MessageCircle },
	shares: { label: m.common_shares, icon: Share2 },
	saves: { label: m.analytics_saves, icon: Bookmark },
	clicks: { label: m.common_clicks, icon: MousePointerClick }
} satisfies Record<NumberKey, { label: () => string; icon: typeof Eye }>;

/** A number in short form, or a dash while no network reported it. */
export function shortNumber(numbers: PostNumbers | undefined, key: NumberKey): string {
	const value = numbers?.[key];
	if (value === undefined) return '–';
	return new Intl.NumberFormat(getLocaleTag(), { notation: 'compact' }).format(value);
}
