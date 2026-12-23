// PostMovo fork: the command palette offers what the sidebar offers. Commands
// of areas hidden from the signed-in user leave it.
import type {
	CommandPaletteGroup,
	CommandPaletteItem
} from '#lib/components/command-palette/palette-store.svelte.ts';
import { feedbackConfigQueryOptions } from '@openpost/query-catalog';
import { queryClient } from '#lib/query/client.ts';
import { feedbackQueryAPI } from '#lib/query/feedback.ts';
import { cachedHiddenAreas } from './settings-areas.ts';

const commandAreas = new Map<string, string>([
	['nav:links', 'links'],
	['nav:link-clicks', 'links'],
	['nav:media', 'media_library'],
	['nav:automations', 'automations'],
	['create:workflow', 'automations']
]);

export function postmovoCommandItems(
	items: readonly CommandPaletteItem[],
	hidden: readonly string[]
): CommandPaletteItem[] {
	return items.filter((item) => !hidden.includes(commandAreas.get(item.id) ?? ''));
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
