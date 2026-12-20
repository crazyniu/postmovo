<script lang="ts">
	// PostMovo fork: Settings › Tags, Buffer's tag list with counts.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import { Label } from '@openpost/ui/components/label';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createTag, deleteTag, tagsQueryOptions, updateTag } from './api.ts';
	import TagChip from './tag-chip.svelte';
	import { nextTagColor, tagColorLabel, tagColors, type Tag, type TagColor } from './tags.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const tags = createQuery(() => tagsQueryOptions(workspaceId));
	const list = $derived(tags.data ?? []);

	let editorOpen = $state(false);
	let editing = $state.raw<Tag>();
	let name = $state('');
	let color = $state<TagColor>('blue');
	function pickColor(value: string) {
		const picked = tagColors.find((option) => option.id === value);
		if (picked) color = picked.id;
	}
	let busy = $state(false);
	let failure = $state('');
	let deleting = $state.raw<Tag>();
	let deleteOpen = $state(false);

	function openEditor(tag?: Tag) {
		editing = tag;
		name = tag?.name ?? '';
		color = tag?.color ?? nextTagColor(list);
		failure = '';
		editorOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !name.trim()) return;
		busy = true;
		failure = '';
		try {
			if (editing) await updateTag(workspaceId, editing.id, name.trim(), color);
			else await createTag(workspaceId, name.trim(), color);
			editorOpen = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tags_save_failed());
		} finally {
			busy = false;
		}
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const tag = deleting;
		if (!tag) return { ok: false };
		try {
			await deleteTag(workspaceId, tag.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_tags_save_failed()) };
		}
	}
</script>

<div class="mb-6 flex flex-wrap items-start gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">{m.postmovo_tags_intro()}</p>
	{#if canEdit && list.length}
		<Button variant="focal" onclick={() => openEditor()}>
			<ThemeIcon role="add" class="size-4" />{m.media_new_tag()}
		</Button>
	{/if}
</div>

{#if tags.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-12 w-full" />{/each}
	</div>
{:else if tags.error}
	<InlineNotice tone="error" message={toUserMessage(tags.error, m.postmovo_tags_load_failed())} />
{:else if !list.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
	>
		<ThemeIcon role="tag" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.media_no_tags()}</p>
		<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_tags_empty()}</p>
		{#if canEdit}
			<Button variant="focal" onclick={() => openEditor()}>
				<ThemeIcon role="add" class="size-4" />{m.media_new_tag()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border">
		{#each list as tag (tag.id)}
			<li class="flex min-h-12 items-center gap-3 px-4 py-2">
				<TagChip name={tag.name} color={tag.color} />
				<span class="text-sm text-muted-foreground">
					{tag.post_count === 1
						? m.activity_thread_post_one({ count: 1 })
						: m.calendar_day_posts_summary({ count: tag.post_count })} ·
					{tag.idea_count === 1
						? m.postmovo_tags_ideas_one({ count: 1 })
						: m.postmovo_tags_ideas({ count: tag.idea_count })}
				</span>
				<span class="flex-1"></span>
				{#if canEdit}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									size="icon-sm"
									variant="ghost"
									aria-label={m.common_more_actions()}
									><ThemeIcon role="more-horizontal" class="size-4" /></Button
								>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="w-44">
							<DropdownMenu.Item onSelect={() => openEditor(tag)}>
								<ThemeIcon role="edit" class="size-4" />{m.common_edit()}
							</DropdownMenu.Item>
							<DropdownMenu.Item
								variant="destructive"
								onSelect={() => {
									deleting = tag;
									deleteOpen = true;
								}}
							>
								<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
							</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<Dialog.Root bind:open={editorOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{editing ? m.postmovo_tags_edit() : m.media_new_tag()}</Dialog.Title>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="tag-name">{m.media_sort_name()}</Label>
				<Input id="tag-name" bind:value={name} maxlength={50} required />
			</div>
			<div class="grid gap-2">
				<span id="tag-color-label" class="mb-1.5 text-sm font-medium">{m.image_editor_color()}</span
				>
				<RadioGroup.Root
					value={color}
					onValueChange={pickColor}
					aria-labelledby="tag-color-label"
					class="flex flex-wrap gap-2"
				>
					{#each tagColors as option (option.id)}
						<!-- The swatch is the radio: its own colour fills it and a ring marks the choice. -->
						<RadioGroup.Item
							value={option.id}
							aria-label={tagColorLabel(option.id)}
							style="background: {option.hex}"
							class="m-1 size-6 border-0 shadow-none after:-inset-1 focus-visible:ring-offset-2 focus-visible:ring-offset-background data-[state=checked]:ring-2 data-[state=checked]:ring-ring data-[state=checked]:ring-offset-2 data-[state=checked]:ring-offset-background [&>[data-slot=radio-group-indicator]]:hidden [@media(pointer:coarse)]:m-2.5"
						/>
					{/each}
				</RadioGroup.Root>
			</div>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="ghost" onclick={() => (editorOpen = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !name.trim()}
					>{editing ? m.common_save() : m.media_create_tag()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.name ?? '' })}
	description={m.postmovo_tags_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
