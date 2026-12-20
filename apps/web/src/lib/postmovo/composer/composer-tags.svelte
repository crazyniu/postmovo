<script lang="ts">
	// PostMovo fork: Buffer's Tags button in the composer's title bar. A saved
	// post's tags change at once; a post not saved yet keeps the choice and
	// takes it when its first save gives it an ID.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { setTags, tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import TagChecklist from '../tags/tag-checklist.svelte';
	import { tagHex, tagIndex, tagsFor } from '../tags/tags.ts';

	let {
		workspaceId,
		publicationId,
		disabled = false
	}: { workspaceId: string; publicationId: string; disabled?: boolean } = $props();

	const tagsQuery = createQuery(() => tagsQueryOptions(workspaceId));
	const assignments = createQuery(() => tagAssignmentsQueryOptions(workspaceId));
	const tags = $derived(tagsQuery.data ?? []);
	const saved = $derived(
		publicationId ? (tagIndex(assignments.data).posts.get(publicationId) ?? []) : []
	);

	// What was chosen in this composer; it leads the saved tags while open.
	let local = $state<string[] | null>(null);
	// The choice still has to reach a post that had no ID when it was made.
	let unsaved = false;
	const selected = $derived(local ?? saved);
	const chosen = $derived(tagsFor(selected, tags));

	async function save(id: string, ids: string[]) {
		try {
			await setTags(workspaceId, 'post', id, ids);
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_tags_save_failed()), 'error');
		}
	}
	function change(ids: string[]) {
		local = ids;
		if (publicationId) void save(publicationId, ids);
		else unsaved = true;
	}
	$effect(() => {
		if (!publicationId || !unsaved || !local) return;
		unsaved = false;
		void save(publicationId, local);
	});
</script>

<Popover.Root>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="outline"
				size="sm"
				class="h-9 max-w-56 shrink-0 gap-1.5 md:h-8"
				{disabled}
				data-testid="composer-tags"
			>
				{#if chosen.length > 0}
					<span class="flex shrink-0 items-center -space-x-0.5" aria-hidden="true">
						{#each chosen.slice(0, 3) as tag (tag.id)}
							<i
								class="size-2.5 rounded-full ring-2 ring-background"
								style:background={tagHex(tag.color)}
							></i>
						{/each}
					</span>
					<span class="truncate"
						>{chosen.length === 1
							? chosen[0]?.name
							: m.postmovo_composer_tags_count({ count: chosen.length })}</span
					>
				{:else}
					<ThemeIcon role="tag" class="size-4" />
					<span>{m.common_tags()}</span>
				{/if}
				<ThemeIcon role="chevron-down" class="size-3.5 text-muted-foreground" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" collisionPadding={8} class="w-64 p-2">
		<TagChecklist {workspaceId} {tags} selected={[...selected]} onchange={change} />
	</Popover.Content>
</Popover.Root>
