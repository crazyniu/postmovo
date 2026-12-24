<script lang="ts">
	// What the workspace wants to post about, as a board of named groups or a
	// gallery. The view and the tags are in the address.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { publicationBuilderConfigQuery } from '#lib/query/publication-builds.ts';
	import { notesQuery } from '#lib/query/scratchpad.ts';
	import CheckMenu from '../kit/check-menu.svelte';
	import Segmented from '../segmented.svelte';
	import { tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import { matchesTags, tagHex, tagIndex, tagsFor } from '../tags/tags.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import { ideaBoardQueryOptions } from './api.ts';
	import { boardColumns, ideaColumn, matchesIdea, unassigned } from './board.ts';
	import CreateTabs from './create-tabs.svelte';
	import GenerateIdeas from './generate-ideas.svelte';
	import IdeaBoard from './idea-board.svelte';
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
	const tagsOf = (item: ScratchpadItem) => tagsFor(ideaTags.get(item.id), tagList);

	const tagFilter = $derived((page.url.searchParams.get('tags') ?? '').split(',').filter(Boolean));
	const view = $derived(page.url.searchParams.get('view') === 'gallery' ? 'gallery' : 'board');
	let search = $state('');
	const filtered = $derived(Boolean(tagFilter.length || search.trim()));
	const shown = (item: ScratchpadItem) =>
		matchesTags(ideaTags.get(item.id), tagFilter) && matchesIdea(item, search);
	const ideas = $derived((notes.data ?? []).filter(shown));

	function setParam(key: string, value: string) {
		const url = new URL(page.url.href);
		if (value) url.searchParams.set(key, value);
		else url.searchParams.delete(key);
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}
	function clearFilters() {
		search = '';
		if (tagFilter.length) setParam('tags', '');
	}

	// The starter columns are stored in English; they read in the reader's language until renamed.
	const starterNames = new Map<string, () => string>([
		['To Do', m.postmovo_ideas_column_todo],
		['In Progress', m.postmovo_ideas_column_doing],
		['Done', m.common_done]
	]);
	// Moves and the editor work on whole groups; a filter only hides cards.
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

	let editorOpen = $state(false);
	let editing = $state.raw<ScratchpadItem>();
	let editingColumn = $state('');
	let generateOpen = $state(false);
	function openIdea(item?: ScratchpadItem, column = unassigned) {
		editing = item;
		editingColumn = item ? ideaColumn(allColumns, item.id) : column;
		editorOpen = true;
	}

	const loading = $derived(Boolean(workspaceId) && (notes.isPending || board.isPending));
	const loadError = $derived(notes.error ?? board.error);
</script>

<PageContainer
	title={m.common_create()}
	themeIconRole="idea"
	{loading}
	loadingLayout="list"
	contentLayout={view === 'board' ? 'fill' : 'document'}
>
	{#snippet navigation()}
		<Toolbar.Root data-testid="ideas-toolbar">
			<CreateTabs active="ideas" />
			<Toolbar.Fill>
				<ListSearch
					label={m.postmovo_ideas_search()}
					clearLabel={m.posts_clear_search()}
					bind:value={search}
					onclear={() => (search = '')}
				/>
			</Toolbar.Fill>
			{#if tagList.length}
				<CheckMenu
					label={m.common_tags()}
					all={m.media_all_tags()}
					options={tagList.map((tag) => ({
						value: tag.id,
						label: tag.name,
						color: tagHex(tag.color)
					}))}
					chosen={tagFilter}
					onchange={(chosen) => setParam('tags', chosen.join(','))}
					testId="ideas-tags"
				/>
			{/if}
			{#if tagFilter.length}<SaveViewButton />{/if}
			<Segmented
				value={view}
				options={[
					{ value: 'board', label: m.scratchpad_board(), icon: 'layout' },
					{ value: 'gallery', label: m.scratchpad_gallery(), icon: 'image' }
				]}
				label={m.postmovo_ideas_view()}
				optionLabels="never"
				onchange={(next) => setParam('view', next === 'gallery' ? next : '')}
				optionTestid="ideas-view"
			/>
			{#if canGenerate}
				<Button variant="outline" onclick={() => (generateOpen = true)}>
					<ThemeIcon role="sparkles" class="size-4" />{m.meme_generator_generate()}
				</Button>
			{/if}
			<Button variant="focal" onclick={() => openIdea()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new()}
			</Button>
		</Toolbar.Root>
	{/snippet}

	{#if loadError}
		<InlineNotice tone="error" message={toUserMessage(loadError, m.scratchpad_error())}>
			{#snippet actions()}
				<Button
					variant="outline"
					onclick={() => {
						void notes.refetch();
						void board.refetch();
					}}>{m.common_retry()}</Button
				>
			{/snippet}
		</InlineNotice>
	{:else if view === 'board'}
		<IdeaBoard
			{workspaceId}
			all={allColumns}
			{columns}
			{filtered}
			{tagsOf}
			onopen={(item) => openIdea(item)}
			onnew={(column) => openIdea(undefined, column)}
		/>
	{:else if gallery.length}
		<CardGrid.Root data-mixed>
			{#each gallery as item (item.id)}
				<IdeaCard
					{item}
					tags={tagsOf(item)}
					group={groupNames.get(ideaColumn(allColumns, item.id)) ?? ''}
					onopen={() => openIdea(item)}
				/>
			{/each}
		</CardGrid.Root>
	{:else if filtered}
		<EmptyState
			themeIconRole="search"
			title={m.stock_media_empty()}
			actionLabel={m.common_clear_filters()}
			onAction={clearFilters}
		/>
	{:else}
		<EmptyState
			themeIconRole="idea"
			title={m.postmovo_ideas_empty()}
			description={m.postmovo_ideas_empty_hint()}
			size="lg"
		/>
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
