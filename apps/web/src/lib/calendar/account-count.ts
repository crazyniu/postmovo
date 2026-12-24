import { m } from '#lib/paraglide/messages.js';

export function accountCountLabel(count: number): string {
	return count === 1 ? m.postmovo_plan_channel_one() : m.theme_preview_channels({ count });
}
