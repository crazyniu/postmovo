<script lang="ts">
	// PostMovo fork: the composer's snippets button. Picking one inserts its
	// text where the cursor is.
	import { Button } from '@openpost/ui/components/button';
	import { goto } from '$app/navigation';
	import { createQuery } from '@tanstack/svelte-query';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { snippetsQueryOptions } from './api.ts';

	interface Props {
		workspaceId: string;
		disabled?: boolean;
		onInsert: (text: string) => void;
	}

	let { workspaceId, disabled = false, onInsert }: Props = $props();

	const snippets = createQuery(() => snippetsQueryOptions(workspaceId));
	const list = $derived(snippets.data ?? []);
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger {disabled}>
		{#snippet child({ props })}
			<Button
				variant="ghost"
				size="icon-sm"
				{...props}
				class="text-muted-foreground"
				aria-label={m.postmovo_snippets_insert()}
				title={m.postmovo_snippets_insert()}
				data-testid="composer-snippets"
			>
				<ThemeIcon role="file" class="size-4" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="start" class="w-72">
		{#each list as snippet (snippet.id)}
			<DropdownMenu.Item onSelect={() => onInsert(snippet.body)}>
				<span class="grid min-w-0 flex-1 gap-0.5">
					<span class="truncate">{snippet.title}</span>
					<span class="truncate text-xs text-muted-foreground">{snippet.body}</span>
				</span>
			</DropdownMenu.Item>
		{:else}
			<p class="px-2 py-1.5 text-sm text-muted-foreground">{m.postmovo_snippets_empty()}</p>
		{/each}
		<DropdownMenu.Separator />
		<DropdownMenu.Item onSelect={() => void goto(resolveAppPath('/settings?tab=snippets'))}
			>{m.postmovo_snippets_manage()}</DropdownMenu.Item
		>
	</DropdownMenu.Content>
</DropdownMenu.Root>
