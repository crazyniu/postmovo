<script lang="ts">
	// The keys that work outside a field, with the names the palette gives them.
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Kbd } from '@openpost/ui/components/kbd';
	import { m } from '#lib/paraglide/messages.js';
	import { formatShortcut } from '#lib/shortcuts.ts';
	import { commandKeys } from './command-keys.ts';
	import { commandPalette } from './palette-store.svelte.ts';

	const rows = $derived([
		{ id: 'palette', label: m.command_palette_title(), keys: [formatShortcut('mod+k')] },
		...commandPalette
			.groups()
			.flatMap((group) => group.items)
			.flatMap(({ id, label }) => {
				const keys = commandKeys.get(id);
				return keys ? [{ id, label, keys }] : [];
			})
	]);
</script>

<Dialog.Root bind:open={commandPalette.shortcutsOpen}>
	<Dialog.Content class="sm:max-w-md" data-testid="shortcuts">
		<Dialog.Header>
			<Dialog.Title>{m.command_palette_shortcuts()}</Dialog.Title>
			<Dialog.Description>{m.command_palette_shortcuts_body()}</Dialog.Description>
		</Dialog.Header>
		<dl class="grid gap-3">
			{#each rows as row (row.id)}
				<div class="flex items-center justify-between gap-4">
					<dt class="min-w-0 truncate">{row.label}</dt>
					<dd class="flex shrink-0 gap-1">
						{#each row.keys as key (key)}<Kbd class="uppercase">{key}</Kbd>{/each}
					</dd>
				</div>
			{/each}
		</dl>
	</Dialog.Content>
</Dialog.Root>
