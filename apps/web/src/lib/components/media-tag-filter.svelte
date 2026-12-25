<script lang="ts">
	import { Toggle } from '@openpost/ui/components/toggle';
	import type { MediaTag } from '#lib/media-tags.ts';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	let {
		tags,
		selectedIds = [],
		untagged = false,
		onChange
	}: {
		tags: MediaTag[];
		selectedIds?: string[];
		untagged?: boolean;
		onChange: (selectedIds: string[], untagged: boolean) => void;
	} = $props();

	function toggle(tagId: string): void {
		onChange(
			selectedIds.includes(tagId)
				? selectedIds.filter((id) => id !== tagId)
				: [...selectedIds, tagId],
			false
		);
	}
</script>

<div class="flex min-w-0 flex-wrap gap-1.5" role="group" aria-label={m.media_filter_by_tag()}>
	<Toggle
		variant="outline"
		size="sm"
		bind:pressed={() => selectedIds.length === 0 && !untagged, () => onChange([], false)}
		>{m.media_all_tags()}</Toggle
	>
	<Toggle variant="outline" size="sm" bind:pressed={() => untagged, () => onChange([], true)}
		>{m.media_untagged()}</Toggle
	>
	{#each tags as tag (tag.id)}
		<Toggle
			variant="outline"
			size="sm"
			class="max-w-48"
			bind:pressed={() => selectedIds.includes(tag.id), () => toggle(tag.id)}
		>
			<ThemeIcon role="tag" />
			<span class="truncate">{tag.name}</span>
			<span class="text-xs text-muted-foreground tabular-nums">{tag.item_count}</span>
		</Toggle>
	{/each}
</div>
