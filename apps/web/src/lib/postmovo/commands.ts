// PostMovo fork: the command palette offers what the sidebar offers. Without a
// link host the link commands leave it.
import type { CommandPaletteGroup } from '#lib/components/command-palette/palette-store.svelte.ts';
import { cachedHiddenAreas } from './settings-areas.ts';

const linkCommands = ['nav:links', 'nav:link-clicks'];

export function postmovoCommands(groups: readonly CommandPaletteGroup[]): CommandPaletteGroup[] {
	if (!cachedHiddenAreas().includes('links')) return [...groups];
	return groups
		.map((group) => ({
			...group,
			items: group.items.filter((item) => !linkCommands.includes(item.id))
		}))
		.filter((group) => group.items.length > 0);
}
