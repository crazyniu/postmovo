<script lang="ts">
	// PostMovo fork: Buffer's Tags filter. Shows what carries any chosen tag.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { tagHex, type Tag } from './tags.ts';

	let {
		tags,
		selected,
		onchange
	}: { tags: readonly Tag[]; selected: readonly string[]; onchange: (ids: string[]) => void } =
		$props();

	function toggle(id: string, on: boolean) {
		onchange(on ? [...selected, id] : selected.filter((value) => value !== id));
	}
</script>

{#if tags.length}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant={selected.length ? 'secondary' : 'outline'} size="sm">
					<ThemeIcon role="tag" class="size-4" />{m.common_tags()}
					{#if selected.length}<span class="tabular-nums">· {selected.length}</span>{/if}
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="max-h-80 w-56 overflow-y-auto">
			{#each tags as tag (tag.id)}
				<DropdownMenu.CheckboxItem
					closeOnSelect={false}
					checked={selected.includes(tag.id)}
					onCheckedChange={(on) => toggle(tag.id, on)}
				>
					<i class="size-2 shrink-0 rounded-full" style:background={tagHex(tag.color)}></i>
					<span class="truncate">{tag.name}</span>
				</DropdownMenu.CheckboxItem>
			{/each}
			{#if selected.length}
				<DropdownMenu.Separator />
				<DropdownMenu.Item onSelect={() => onchange([])}>{m.compose_clear()}</DropdownMenu.Item>
			{/if}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
