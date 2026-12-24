<script lang="ts">
	// PostMovo fork: Buffer's Create page, Ideas as a board of named groups or
	// a gallery. Ideas are Scratchpad items; groups and order are the fork's.
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { tick } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { publicationBuilderConfigQuery } from '#lib/query/publication-builds.ts';
	import { notesQuery } from '#lib/query/scratchpad.ts';
	import { showToast } from '#lib/toast.ts';
	import {
		addGroup,
		ideaBoardQueryOptions,
		orderGroups,
		placeIdeas,
		removeGroup,
		renameGroup
	} from './api.ts';
	import {
		boardColumns,
		ideaColumn,
		moveIdea,
		unassigned,
		wholeColumnIndex,
		type BoardColumn
	} from './board.ts';
	import { tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import TagFilter from '../tags/tag-filter.svelte';
	import { matchesTags, tagIndex, tagsFor } from '../tags/tags.ts';
	import Segmented from '../segmented.svelte';
	import CreateTabs from './create-tabs.svelte';
	import GenerateIdeas from './generate-ideas.svelte';
	import IdeaCard from './idea-card.svelte';
	import IdeaEditor from './idea-editor.svelte';

	let { workspaceId }: { workspaceId: string } = $props();

	const notes = createQuery(() => notesQuery(workspaceId));
	const board = createQuery(() => ideaBoardQueryOptions(workspaceId));
	const accounts = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const builder = createQuery(() => publicationBuilderConfigQuery());
	const platforms = $derived([
		...new Set(
			(accounts.data ?? [])
				.map((account) => account.platform)
				.filter((platform) => platform !== 'devnull')
		)
	]);
	const canGenerate = $derived(builder.data?.available === true && platforms.length > 0);

	const tags = createQuery(() => tagsQueryOptions(workspaceId));
	const assignments = createQuery(() => tagAssignmentsQueryOptions(workspaceId));
	const tagList = $derived(tags.data ?? []);
	const ideaTags = $derived(tagIndex(assignments.data).ideas);
	const tagFilter = $derived((page.url.searchParams.get('tags') ?? '').split(',').filter(Boolean));
	const shown = (item: ScratchpadItem) => matchesTags(ideaTags.get(item.id), tagFilter);
	const ideas = $derived((notes.data ?? []).filter(shown));
	function setTagFilter(ids: string[]) {
		const url = new URL(page.url.href);
		if (ids.length) url.searchParams.set('tags', ids.join(','));
		else url.searchParams.delete('tags');
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}

	// The starter columns are stored in English; they read in the reader's language until renamed.
	const starterNames = new Map<string, () => string>([
		['To Do', m.postmovo_ideas_column_todo],
		['In Progress', m.postmovo_ideas_column_doing],
		['Done', m.common_done]
	]);
	// Moves and the editor work on whole groups; a tag filter only hides cards.
	const allColumns = $derived(
		boardColumns(
			notes.data ?? [],
			(board.data?.groups ?? []).map((group) => ({
				...group,
				name: starterNames.get(group.name)?.() ?? group.name
			})),
			board.data?.placements ?? [],
			m.video_editor_shortcuts_unassigned()
		)
	);
	const columns = $derived(
		allColumns.map((column) => ({ ...column, ideas: column.ideas.filter(shown) }))
	);
	const groupNames = $derived(new Map(columns.map((column) => [column.id, column.name])));
	const gallery = $derived(ideas.toSorted((a, b) => b.created_at.localeCompare(a.created_at)));
	const view = $derived(page.url.searchParams.get('view') === 'gallery' ? 'gallery' : 'board');
	const viewOptions: { id: 'board' | 'gallery'; label: () => string; icon: ThemeIconRole }[] = [
		{ id: 'board', label: () => m.scratchpad_board(), icon: 'layout' },
		{ id: 'gallery', label: () => m.scratchpad_gallery(), icon: 'image' }
	];
	function viewHref(id: 'board' | 'gallery') {
		const url = new URL(page.url.href);
		if (id === 'gallery') url.searchParams.set('view', 'gallery');
		else url.searchParams.delete('view');
		return `${url.pathname}${url.search}`;
	}

	// Editor
	let editorOpen = $state(false);
	let editing = $state.raw<ScratchpadItem>();
	let editingColumn = $state('');
	let generateOpen = $state(false);
	function openIdea(item?: ScratchpadItem, column = unassigned) {
		editing = item;
		editingColumn = item ? ideaColumn(allColumns, item.id) : column;
		editorOpen = true;
	}

	// Groups. Group ids are UUIDs, so this key never names one.
	const newGroup = 'new';
	let failure = $state('');
	let naming = $state<{ id: string; name: string }>();
	let nameField = $state<HTMLInputElement | null>(null);
	let deleting = $state<BoardColumn>();
	let deleteOpen = $state(false);
	async function startNaming(id: string, name: string) {
		naming = { id, name };
		await tick();
		nameField?.focus();
		nameField?.select();
	}
	async function finishNaming() {
		const current = naming;
		naming = undefined;
		const name = current?.name.trim();
		if (!current || !name) return;
		try {
			if (current.id === newGroup) await addGroup(workspaceId, name);
			else if (name !== groupNames.get(current.id))
				await renameGroup(workspaceId, current.id, name);
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		}
	}
	function nameKeydown(event: KeyboardEvent) {
		if (event.key === 'Enter') {
			event.preventDefault();
			void finishNaming();
		} else if (event.key === 'Escape') {
			event.preventDefault();
			naming = undefined;
		}
	}
	async function shiftGroup(id: string, by: number) {
		const ids = columns.slice(1).map((column) => column.id);
		const from = ids.indexOf(id);
		const to = from + by;
		if (from < 0 || to < 0 || to >= ids.length) return;
		ids.splice(to, 0, ...ids.splice(from, 1));
		try {
			await orderGroups(workspaceId, ids);
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		}
	}
	async function confirmDeleteGroup(): Promise<DestructiveActionOutcome> {
		const group = deleting;
		if (!group) return { ok: false };
		try {
			await removeGroup(workspaceId, group.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.scratchpad_failed()) };
		}
	}

	// Drag and drop. The editor's Group field is the keyboard way to move an idea.
	let dragged = $state('');
	let drop = $state<{ column: string; index: number }>();
	function dragStart(event: DragEvent, id: string) {
		dragged = id;
		event.dataTransfer?.setData('text/plain', id);
		if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
	}
	function dragOver(event: DragEvent, column: BoardColumn) {
		if (!dragged) return;
		event.preventDefault();
		const list = event.currentTarget instanceof HTMLElement ? event.currentTarget : null;
		const cards = [...(list?.querySelectorAll<HTMLElement>('[data-idea]') ?? [])];
		const index = cards.findIndex((card) => {
			const box = card.getBoundingClientRect();
			return event.clientY < box.top + box.height / 2;
		});
		drop = { column: column.id, index: index < 0 ? cards.length : index };
	}
	async function dropIdea(event: DragEvent) {
		event.preventDefault();
		const target = drop;
		const id = dragged;
		dragged = '';
		drop = undefined;
		if (!target || !id) return;
		const ideasIn = (list: readonly BoardColumn[]) =>
			list.find((column) => column.id === target.column)?.ideas ?? [];
		const index = wholeColumnIndex(ideasIn(columns), ideasIn(allColumns), target.index);
		const move = moveIdea(allColumns, id, target.column, index);
		if (!move) return;
		try {
			await placeIdeas(workspaceId, move.groupId, move.itemIds);
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		}
	}
	function dragEnd() {
		dragged = '';
		drop = undefined;
	}

	const loading = $derived(Boolean(workspaceId) && (notes.isPending || board.isPending));
	const loadError = $derived(notes.error ?? board.error);
	$effect(() => {
		if (!failure) return;
		showToast(failure, 'error');
		failure = '';
	});
</script>

<PageContainer
	title={m.common_create()}
	themeIconRole="idea"
	headerActionLayout="inline"
	{loading}
	loadingLayout="list"
	contentLayout={view === 'board' ? 'fill' : 'document'}
>
	{#snippet trailing()}
		<SaveViewButton />
	{/snippet}
	{#snippet actions()}
		<TagFilter tags={tagList} selected={tagFilter} onchange={setTagFilter} />
		<Segmented
			value={view}
			options={viewOptions.map((option) => ({
				value: option.id,
				label: option.label(),
				icon: option.icon,
				href: viewHref(option.id)
			}))}
			label={m.postmovo_ideas_view()}
			optionLabels="never"
		/>
		{#if canGenerate}
			<Button variant="outline" onclick={() => (generateOpen = true)}>
				<ThemeIcon role="sparkles" class="size-4" />{m.meme_generator_generate()}
			</Button>
		{/if}
		<Button variant="outline" onclick={() => openIdea()}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new()}
		</Button>
	{/snippet}
	{#snippet navigation()}
		<CreateTabs active="ideas" />
	{/snippet}

	{#if loadError}
		<InlineNotice tone="error" message={toUserMessage(loadError, m.scratchpad_error())}>
			{#snippet actions()}
				<Button
					size="sm"
					variant="outline"
					onclick={() => {
						void notes.refetch();
						void board.refetch();
					}}>{m.common_retry()}</Button
				>
			{/snippet}
		</InlineNotice>
	{:else if view === 'gallery'}
		{#if gallery.length}
			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
				{#each gallery as item (item.id)}
					<IdeaCard
						{item}
						tags={tagsFor(ideaTags.get(item.id), tagList)}
						group={groupNames.get(ideaColumn(allColumns, item.id)) ?? ''}
						onopen={() => openIdea(item)}
					/>
				{/each}
			</div>
		{:else}
			<EmptyState
				themeIconRole="idea"
				title={m.postmovo_ideas_empty()}
				description={m.postmovo_ideas_empty_hint()}
			/>
		{/if}
	{:else}
		<div class="flex min-h-0 flex-1 items-start gap-3 overflow-x-auto pb-4">
			{#each columns as column, position (column.id)}
				<section
					aria-label={column.name}
					class={[
						'flex max-h-full max-w-80 min-w-60 flex-1 flex-col rounded-xl bg-muted/55 p-2 transition-shadow',
						drop?.column === column.id && 'ring-2 ring-ring'
					]}
				>
					<header class="flex min-h-9 items-center gap-2 px-1 pb-1.5">
						{#if naming && naming.id === column.id}
							<Input
								bind:ref={nameField}
								bind:value={naming.name}
								maxlength={100}
								aria-label={m.postmovo_ideas_group_name()}
								class="h-8"
								onkeydown={nameKeydown}
								onblur={finishNaming}
							/>
						{:else}
							<h3 class="min-w-0 truncate text-sm font-semibold">{column.name}</h3>
							<span
								class="rounded-full bg-background/80 px-1.5 py-0.5 text-xs text-muted-foreground tabular-nums"
								>{column.ideas.length}</span
							>
							<span class="flex-1"></span>
							<Button
								size="icon-sm"
								variant="ghost"
								aria-label={m.postmovo_ideas_new_in({ group: column.name })}
								onclick={() => openIdea(undefined, column.id)}
								><ThemeIcon role="add" class="size-4" /></Button
							>
							{#if column.id !== unassigned}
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
									<DropdownMenu.Content align="end" class="w-48">
										<DropdownMenu.Item onSelect={() => startNaming(column.id, column.name)}>
											<ThemeIcon role="edit" class="size-4" />{m.common_rename()}
										</DropdownMenu.Item>
										{#if position > 1}
											<DropdownMenu.Item onSelect={() => shiftGroup(column.id, -1)}>
												<ThemeIcon
													role="arrow-left"
													class="size-4"
												/>{m.postmovo_ideas_move_earlier()}
											</DropdownMenu.Item>
										{/if}
										{#if position < columns.length - 1}
											<DropdownMenu.Item onSelect={() => shiftGroup(column.id, 1)}>
												<ThemeIcon
													role="arrow-right"
													class="size-4"
												/>{m.postmovo_ideas_move_later()}
											</DropdownMenu.Item>
										{/if}
										<DropdownMenu.Separator />
										<DropdownMenu.Item
											variant="destructive"
											onSelect={() => {
												deleting = column;
												deleteOpen = true;
											}}
										>
											<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
										</DropdownMenu.Item>
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							{/if}
						{/if}
					</header>
					<div
						role="list"
						class="grid min-h-16 gap-2 overflow-y-auto"
						ondragover={(event) => dragOver(event, column)}
						ondrop={dropIdea}
					>
						{#each column.ideas as item, index (item.id)}
							<div role="listitem" class="relative">
								{#if drop?.column === column.id && drop.index === index}
									<span class="absolute inset-x-1 -top-1.5 h-0.5 rounded bg-ring"></span>
								{/if}
								<IdeaCard
									{item}
									tags={tagsFor(ideaTags.get(item.id), tagList)}
									draggable={!tagFilter.length}
									dragging={dragged === item.id}
									onopen={() => openIdea(item, column.id)}
									ondragstart={(event) => dragStart(event, item.id)}
									ondragend={dragEnd}
								/>
							</div>
						{:else}
							<p class="px-2 py-3 text-sm text-muted-foreground">
								{column.id === unassigned && !(notes.data ?? []).length
									? m.postmovo_ideas_empty_hint()
									: m.postmovo_ideas_drop_here()}
							</p>
						{/each}
						{#if drop?.column === column.id && drop.index === column.ideas.length && column.ideas.length}
							<span class="mx-1 h-0.5 rounded bg-ring"></span>
						{/if}
					</div>
					<Button
						variant="ghost"
						class="mt-1.5 justify-start text-muted-foreground"
						onclick={() => openIdea(undefined, column.id)}
					>
						<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new()}
					</Button>
				</section>
			{/each}
			<div class="shrink-0">
				{#if naming && naming.id === newGroup}
					<Input
						bind:ref={nameField}
						bind:value={naming.name}
						class="w-60"
						maxlength={100}
						aria-label={m.postmovo_ideas_group_name()}
						placeholder={m.postmovo_ideas_group_name()}
						onkeydown={nameKeydown}
						onblur={finishNaming}
					/>
				{:else}
					<Button
						variant="outline"
						size="icon-sm"
						class="mt-2 text-muted-foreground"
						title={m.postmovo_ideas_new_group()}
						aria-label={m.postmovo_ideas_new_group()}
						onclick={() => startNaming(newGroup, '')}
					>
						<ThemeIcon role="add" class="size-4" />
					</Button>
				{/if}
			</div>
		</div>
	{/if}
</PageContainer>

<IdeaEditor
	bind:open={editorOpen}
	{workspaceId}
	item={editing}
	column={editingColumn}
	columns={allColumns}
	tags={tagList}
	tagIds={editing ? (ideaTags.get(editing.id) ?? []) : []}
/>
{#if canGenerate}
	<GenerateIdeas bind:open={generateOpen} {workspaceId} {platforms} />
{/if}
<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_ideas_delete_group_title({ group: deleting?.name ?? '' })}
	description={m.postmovo_ideas_delete_group_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDeleteGroup}
/>
