<script lang="ts">
	import { Kbd } from '@openpost/ui/components/kbd';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as Command from '@openpost/ui/components/command';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { formatShortcut } from '#lib/shortcuts.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import { createAppCommandProvider } from './app-commands';
	import { registerChannelCommands } from './channel-commands.svelte';
	import { registerPostCommands } from './recent-posts-commands.svelte';
	import { commandKeys } from './command-keys';
	import { paletteScore } from './palette-score';
	import ShortcutsDialog from './shortcuts-dialog.svelte';
	import {
		commandPalette,
		registerCommandProvider,
		type CommandPaletteItem
	} from './palette-store.svelte';

	const unsavedChanges = getOptionalUnsavedChanges();
	const appCommands = createAppCommandProvider({
		unsavedChanges
	});
	$effect(() => registerCommandProvider('app', appCommands));
	registerPostCommands();
	registerChannelCommands();

	// bits points aria-controls at a Viewport this palette does not render.
	const listId = 'command-palette-list';
	const groups = $derived(commandPalette.isOpen ? commandPalette.groups() : []);
	const recent = $derived(commandPalette.query.trim() ? [] : commandPalette.recentItems(groups));

	function searchTerms(item: CommandPaletteItem): string[] {
		return [item.label, item.context ?? '', ...(item.keywords ?? [])].filter(Boolean);
	}

	// Score the label first, then context and keywords: item values are ids, not copy.
	function filter(_value: string, search: string, keywords?: string[]) {
		return keywords?.length ? paletteScore(search, keywords) : 0;
	}

	function run(item: CommandPaletteItem) {
		void commandPalette.run(item);
	}

	let input = $state<HTMLInputElement | null>(null);

	// Focus the search at once so keys typed right after ⌘K land in it.
	function focusSearch(event: Event) {
		event.preventDefault();
		input?.focus();
	}

	function onOpenChange(open: boolean) {
		if (!open) commandPalette.close();
	}
</script>

{#snippet key(text: string)}
	<Kbd>{text}</Kbd>
{/snippet}

{#snippet row(item: CommandPaletteItem, valuePrefix: string, context: string | undefined)}
	{@const keys = commandKeys.get(item.id)}
	<Command.Item
		value={`${valuePrefix}${item.id}`}
		keywords={searchTerms(item)}
		disabled={item.disabled}
		onSelect={() => run(item)}
		class="[@media(pointer:coarse)]:min-h-11"
		data-testid="command-palette-item"
		data-command-id={item.id}
	>
		{#if item.icon}
			<ThemeIcon role={item.icon} class="size-4 shrink-0 text-muted-foreground" />
		{:else}
			<span class="size-4 shrink-0" aria-hidden="true"></span>
		{/if}
		<span class="flex min-w-0 flex-1 flex-col">
			<span class="flex min-w-0 items-baseline gap-2">
				<span class="min-w-0 truncate">{item.label}</span>
				{#if context}
					<span class="max-w-[45%] shrink-0 truncate text-muted-foreground">{context}</span>
				{/if}
			</span>
			{#if item.disabled && item.reason}
				<span class="text-xs text-muted-foreground">{item.reason}</span>
			{/if}
		</span>
		{#if item.shortcut}
			<Command.Shortcut class="tracking-normal"
				>{@render key(formatShortcut(item.shortcut))}</Command.Shortcut
			>
		{:else if keys}
			<Command.Shortcut class="flex gap-1 tracking-normal uppercase"
				>{#each keys as part (part)}{@render key(part)}{/each}</Command.Shortcut
			>
		{/if}
	</Command.Item>
{/snippet}

<Dialog.Root bind:open={commandPalette.isOpen} {onOpenChange}>
	<Dialog.Content
		showCloseButton={false}
		onOpenAutoFocus={focusSearch}
		overlayProps={{ class: 'bg-background/70 backdrop-blur-sm motion-reduce:animate-none' }}
		class="top-[max(1rem,15dvh)] w-[min(42rem,calc(100vw-1rem))] max-w-none translate-y-0 gap-0 overflow-hidden bg-popover p-0 shadow-md motion-reduce:animate-none sm:w-[min(42rem,calc(100vw-2rem))] sm:max-w-none"
		data-testid="command-palette"
	>
		<Dialog.Title class="sr-only">{m.command_palette_title()}</Dialog.Title>
		<Dialog.Description class="sr-only">{m.command_palette_description()}</Dialog.Description>
		<Command.Root {filter} loop class="min-w-0 rounded-none bg-popover p-0">
			<Command.Input
				bind:value={commandPalette.query}
				bind:ref={input}
				placeholder={m.command_palette_placeholder()}
				aria-controls={listId}
				data-testid="command-palette-input"
			>
				{#snippet trailing()}{@render key(formatShortcut('mod+k'))}{/snippet}
			</Command.Input>
			<Command.List
				id={listId}
				aria-label={m.command_palette_title()}
				class="max-h-[min(24rem,calc(100dvh-12rem))] [&_[data-slot=command-group]+[data-slot=command-group]]:border-t"
			>
				<Command.Empty class="py-8 text-sm text-muted-foreground">
					{m.command_palette_empty()}
				</Command.Empty>
				{#if recent.length > 0}
					<Command.Group heading={m.command_palette_group_recent()} value="recent">
						{#each recent as item (item.id)}
							{@render row(item, 'recent:', item.context)}
						{/each}
					</Command.Group>
				{/if}
				{#each groups as group (group.id)}
					<Command.Group heading={group.heading} value={`group:${group.id}`}>
						{#each group.items as item (item.id)}
							{@render row(item, '', item.context)}
						{/each}
					</Command.Group>
				{/each}
			</Command.List>
			<div
				class="flex h-9 shrink-0 items-center gap-3 border-t px-3 text-xs font-medium text-muted-foreground [@media(pointer:coarse)]:hidden"
				aria-hidden="true"
			>
				<span class="flex items-center gap-1.5">{@render key('↵')}{m.postmovo_mail_open()}</span>
				<span class="flex items-center gap-1.5"
					>{@render key('↑')}{@render key('↓')}{m.command_palette_move()}</span
				>
				<span class="ms-auto flex items-center gap-1.5">{@render key('esc')}{m.common_close()}</span
				>
			</div>
		</Command.Root>
	</Dialog.Content>
</Dialog.Root>

<ShortcutsDialog />
