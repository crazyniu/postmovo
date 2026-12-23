// PostMovo fork: the command palette offers what the sidebar offers. Commands
// of areas hidden from the signed-in user leave it.
import type {
	CommandPaletteGroup,
	CommandPaletteItem
} from '#lib/components/command-palette/palette-store.svelte.ts';
import { cachedHiddenAreas } from './settings-areas.ts';

const commandAreas = new Map<string, string>([
	['nav:links', 'links'],
	['nav:link-clicks', 'links'],
	['nav:media', 'media_library']
]);

export function postmovoCommandItems(
	items: readonly CommandPaletteItem[],
	hidden: readonly string[]
): CommandPaletteItem[] {
	return items.filter((item) => !hidden.includes(commandAreas.get(item.id) ?? ''));
}

export function postmovoCommands(groups: readonly CommandPaletteGroup[]): CommandPaletteGroup[] {
	const hidden = cachedHiddenAreas() ?? [];
	return groups
		.map((group) => ({
			...group,
			items: postmovoCommandItems(group.items, hidden)
		}))
		.filter((group) => group.items.length > 0);
}
