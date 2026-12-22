<script lang="ts">
	// PostMovo fork: Add tag, for the idea editor.
	import * as Popover from '@openpost/ui/components/popover';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import TagChecklist from './tag-checklist.svelte';
	import type { Tag } from './tags.ts';

	let {
		workspaceId,
		tags,
		selected,
		onchange
	}: {
		workspaceId: string;
		tags: readonly Tag[];
		selected: readonly string[];
		onchange: (ids: string[]) => void;
	} = $props();
</script>

<Popover.Root>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" size="sm">
				<ThemeIcon role="tag" class="size-4" />{m.compose_add_media_tag()}
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" collisionPadding={8} class="w-64 p-2">
		<TagChecklist {workspaceId} {tags} {selected} {onchange} />
	</Popover.Content>
</Popover.Root>
