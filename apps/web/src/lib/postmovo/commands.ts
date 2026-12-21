// PostMovo fork: the command palette offers what the sidebar offers. Commands
// of areas hidden from the signed-in user leave it, and for a customer the
// upstream Inbox, Analytics and Scratchpad commands open Community, Insights
// and Create.
import { goto } from '$app/navigation';
import { resolveAppPath } from '#lib/app-path.ts';
import type {
	CommandPaletteGroup,
	CommandPaletteItem
} from '#lib/components/command-palette/palette-store.svelte.ts';
import { feedbackConfigQueryOptions } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { feedbackQueryAPI } from '#lib/query/feedback.ts';
import { cachedHiddenAreas } from './settings-areas.ts';
import { communityPath, createPath, insightsPath } from './shell.ts';

const commandAreas = new Map<string, string>([
	['nav:studio', 'studio'],
	['nav:video-editor', 'studio'],
	['nav:image-editor', 'studio'],
	['nav:recorder', 'studio'],
	['nav:templates', 'studio'],
	['nav:voice-profiles', 'studio'],
	['nav:prompts', 'studio'],
	['create:video', 'studio'],
	['create:quick-trim', 'studio'],
	['create:image', 'studio'],
	['nav:links', 'links'],
	['nav:link-clicks', 'links'],
	['nav:media', 'media_library'],
	['nav:automations', 'automations'],
	['create:workflow', 'automations']
]);

const replacedCommands = new Map<string, { label: () => string; path: string }>([
	['nav:inbox', { label: m.postmovo_nav_community, path: communityPath }],
	['nav:analytics', { label: m.postmovo_nav_insights, path: insightsPath }],
	['nav:ideas', { label: m.common_create, path: createPath }],
	['nav:accounts', { label: m.postmovo_sidebar_channels, path: '/settings?tab=channels' }]
]);

export function postmovoCommandItems(
	items: readonly CommandPaletteItem[],
	hidden: readonly string[]
): CommandPaletteItem[] {
	if (!hidden.length) return [...items];
	return items
		.filter((item) => !hidden.includes(commandAreas.get(item.id) ?? ''))
		.map((item) => {
			const replaced = replacedCommands.get(item.id);
			if (!replaced) return item;
			return {
				...item,
				label: replaced.label(),
				run: () => goto(resolveAppPath(replaced.path))
			};
		});
}

// Feedback is offered only where the server has somewhere to send it; the
// shell reads that once (`hidden-area-guard.svelte`).
function feedbackOff(): boolean {
	const config = queryClient.getQueryData<{ enabled?: boolean }>(
		feedbackConfigQueryOptions(feedbackQueryAPI).queryKey
	);
	return config?.enabled !== true;
}

export function postmovoCommands(groups: readonly CommandPaletteGroup[]): CommandPaletteGroup[] {
	const hidden = cachedHiddenAreas() ?? [];
	const noFeedback = feedbackOff();
	return groups
		.map((group) => ({
			...group,
			items: postmovoCommandItems(group.items, hidden).filter(
				(item) => !(noFeedback && item.id === 'preferences:feedback')
			)
		}))
		.filter((group) => group.items.length > 0);
}
