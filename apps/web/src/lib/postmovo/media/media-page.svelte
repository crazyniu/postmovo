<script lang="ts">
	// The media library: every file as a card or a row under one toolbar. A click
	// on a file opens its details beside the list, and files dropped anywhere on
	// the page are uploaded.
	import { onDestroy, tick } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import MediaTagPicker from '#lib/components/media-tag-picker.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import RenameDialog from '#lib/components/rename-dialog.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import type { MediaItem } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import PageNote from '../kit/page-note.svelte';
	import Pager from '../kit/pager.svelte';
	import SelectionBar from '../kit/selection-bar.svelte';
	import { MEDIA_POST_LIMIT, MediaActions } from './media-actions.svelte.ts';
	import MediaCard from './media-card.svelte';
	import MediaDrawer from './media-drawer.svelte';
	import {
		MEDIA_PAGE_SIZE,
		MediaLibrary,
		type MediaDiscoverySnapshot
	} from './media-library.svelte.ts';
	import MediaMeasuresDrawer from './media-measures-drawer.svelte';
	import MediaTable from './media-table.svelte';
	import MediaTagsDrawer from './media-tags-drawer.svelte';
	import MediaToolbar from './media-toolbar.svelte';
	import MediaUploadDrawer from './media-upload-drawer.svelte';
	import { isGone } from './media-words.ts';

	const actorID = $derived($auth.user?.id ?? '');
	const library = new MediaLibrary(() => ({
		actorID,
		workspaceID: workspaceCtx.currentWorkspace?.id ?? ''
	}));
	const commands = new MediaActions(library);
	onDestroy(() => {
		library.dispose();
		commands.dispose();
	});

	// The browser's Back brings the filters and the page back.
	export const capture = () => library.snapshot(actorID);
	export const restore = (saved: MediaDiscoverySnapshot) => void library.restore(saved, actorID);

	const discovery = $derived(library.discovery);
	const trash = $derived(discovery.lifecycleView === 'trash');
	const canEdit = $derived(
		library.tagsQuery.data ? library.canEdit : Boolean(workspaceCtx.currentWorkspace?.can_edit)
	);
	const canUpload = $derived(canEdit && !trash);
	const timeZone = $derived(workspaceCtx.settings.timezone || 'UTC');
	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeZone }));
	const formatDate = (value: string) => (value ? day.format(new Date(value)) : '');
	const listError = $derived(
		library.list.isError ? toUserMessage(library.list.error, m.media_load_failed()) : ''
	);
	// Nothing to search or sort: the page is only its first step.
	const first = $derived(
		Boolean(library.list.data) &&
			library.total === 0 &&
			!library.filtered &&
			discovery.lifecycleView === 'library'
	);
	const searched = $derived(
		discovery.appliedSearch && library.list.isSuccess && !library.list.isPlaceholderData
			? library.total === 1
				? m.media_search_result_one({ query: discovery.appliedSearch })
				: m.common_results_for({ count: library.total, query: discovery.appliedSearch })
			: ''
	);
	const tagNames = (media: MediaItem) =>
		library.tags.filter((tag) => media.tags.includes(tag.id)).map((tag) => tag.name);

	let uploadOpen = $state(false);
	let droppedFiles = $state.raw<File[]>([]);
	let measuresOpen = $state(false);
	let tagsOpen = $state(false);
	let renameOpen = $state(false);
	let renaming = $state.raw<MediaItem | null>(null);

	/** The file whose details are open. Closes when the account or workspace changes. */
	let openedID = $derived.by(() => {
		void library.scopeKey;
		return '';
	});
	/** Its deletion was refused, because something uses it. */
	let blocked = $state(false);
	const openedIndex = $derived(library.items.findIndex((item) => item.id === openedID));
	const opened = $derived(library.items[openedIndex] ?? null);

	function open(media: MediaItem, refused = false) {
		blocked = refused;
		openedID = media.id;
	}
	function close() {
		openedID = '';
		blocked = false;
	}
	function neighbour(offset: number) {
		const media = openedIndex < 0 ? undefined : library.items[openedIndex + offset];
		return media && (() => open(media));
	}

	const chosen = $derived(library.selectedItems());
	const allFavorites = $derived(chosen.length > 0 && chosen.every((item) => item.is_favorite));
	const unavailable = $derived(chosen.some(isGone) ? m.media_file_deleted() : '');
	const tooMany = $derived(
		chosen.length > MEDIA_POST_LIMIT ? m.media_use_in_post_limit({ count: MEDIA_POST_LIMIT }) : ''
	);
	/** The tags every chosen file has, and those only some have. */
	const chosenTags = $derived.by(() => {
		const count = (id: string) => chosen.filter((item) => item.tags.includes(id)).length;
		const ids = library.tags.map((tag) => tag.id);
		return {
			all: ids.filter((id) => count(id) === chosen.length),
			some: ids.filter((id) => count(id) > 0 && count(id) < chosen.length)
		};
	});

	async function moveToTrash(items: MediaItem[]) {
		const refused = await commands.trash(items);
		const [only] = refused;
		if (only && items.length === 1) return open(only, true);
		if (refused.length < items.length) {
			if (items.some((item) => item.id === openedID)) close();
			await tick();
			keepFocus();
		}
		if (items.length > 1) library.clearSelection();
	}
	/** A removed file takes its focused button with it; the keyboard stays on the page. */
	function keepFocus() {
		const active = document.activeElement;
		if (active && active !== document.body && active.isConnected) return;
		const heading = document.querySelector<HTMLElement>('main h1');
		if (!heading) return;
		heading.tabIndex = -1;
		heading.focus();
	}
	async function replace(media: MediaItem, file: File) {
		const replacement = await commands.replace(media, file);
		if (replacement && openedID === media.id) openedID = replacement.id;
	}

	function actionsFor(media: MediaItem): MoreAction[] {
		if (trash)
			return canEdit
				? [
						{
							id: 'restore',
							label: m.common_restore(),
							icon: 'refresh',
							run: () => void commands.restore([media.id])
						}
					]
				: [];
		const download: MoreAction = {
			id: 'download',
			label: m.common_download(),
			icon: 'download',
			run: () => void commands.download(media)
		};
		if (!canEdit) return isGone(media) ? [] : [download];
		const actions: MoreAction[] = [
			{
				id: 'use',
				label: m.media_use_in_post(),
				icon: 'compose',
				run: () => commands.useInPost([media.id])
			},
			{
				id: 'favorite',
				label: media.is_favorite ? m.media_unfavorite() : m.media_favorite(),
				icon: 'favorite',
				run: () => void commands.toggleFavorite(media)
			},
			{
				id: 'rename',
				label: m.common_rename(),
				icon: 'edit',
				run: () => {
					renaming = media;
					renameOpen = true;
				}
			},
			{
				id: 'duplicate',
				label: m.common_duplicate(),
				icon: 'copy',
				run: () => void commands.duplicate(media)
			},
			download,
			{
				id: 'delete',
				label: m.common_delete(),
				icon: 'delete',
				destructive: true,
				run: () => void moveToTrash([media])
			}
		];
		return isGone(media)
			? actions.filter(({ id }) => !['use', 'download', 'duplicate'].includes(id))
			: actions;
	}

	function openUpload(files: File[] = []) {
		droppedFiles = files;
		uploadOpen = true;
	}
	// Files dropped anywhere on the page; once the upload drawer is open it takes them.
	let dragDepth = $state(0);
	const carriesFiles = (event: DragEvent) =>
		[...(event.dataTransfer?.types ?? [])].includes('Files');
	function dragEnter(event: DragEvent) {
		if (!canUpload || uploadOpen || !carriesFiles(event)) return;
		event.preventDefault();
		dragDepth++;
	}
	function dragOver(event: DragEvent) {
		if (!carriesFiles(event)) return;
		event.preventDefault();
		if (event.dataTransfer)
			event.dataTransfer.dropEffect = canUpload && !uploadOpen ? 'copy' : 'none';
	}
	function dragLeave(event: DragEvent) {
		if (carriesFiles(event)) dragDepth = Math.max(0, dragDepth - 1);
	}
	function drop(event: DragEvent) {
		if (!carriesFiles(event)) return;
		event.preventDefault();
		const wanted = dragDepth > 0 && canUpload && !uploadOpen;
		dragDepth = 0;
		const files = [...(event.dataTransfer?.files ?? [])];
		if (wanted && files.length) openUpload(files);
	}

	function keydown(event: KeyboardEvent) {
		if (!library.selecting || event.defaultPrevented) return;
		const target = event.target instanceof Element ? event.target : null;
		if (
			target?.closest('input, textarea, [contenteditable="true"], [role="dialog"], [role="menu"]')
		)
			return;
		const all =
			(event.metaKey || event.ctrlKey) && !event.altKey && event.key.toLowerCase() === 'a';
		if (!all && event.key !== 'Escape') return;
		event.preventDefault();
		if (all) library.select(library.items.map((item) => item.id));
		else library.clearSelection();
	}
</script>

<svelte:head>
	<title>{m.postmovo_admin_media_library()} - PostMovo</title>
</svelte:head>
<svelte:window
	ondragenter={dragEnter}
	ondragover={dragOver}
	ondragleave={dragLeave}
	ondrop={drop}
	onkeydown={keydown}
/>

{#snippet retry(run: () => void)}
	<Button variant="outline" onclick={run}>{m.common_retry()}</Button>
{/snippet}

{#if dragDepth > 0}
	<div data-slot="drop-cover" aria-hidden="true" data-testid="media-drop-overlay">
		<p><ThemeIcon role="upload" class="size-6" />{m.media_drop_to_upload()}</p>
	</div>
{/if}

<PageContainer
	title={m.postmovo_admin_media_library()}
	themeIconRole="media"
	loading={library.initialLoading}
	loadingLayout="gallery"
>
	<div data-slot="page-stack">
		{#if library.tagsQuery.isError}
			<InlineNotice
				tone="warning"
				message={toUserMessage(library.tagsQuery.error, m.postmovo_tags_load_failed())}
			>
				{#snippet actions()}{@render retry(() => void library.tagsQuery.refetch())}{/snippet}
			</InlineNotice>
		{/if}

		{#if chosen.length}
			<SelectionBar count={chosen.length} onclear={() => library.clearSelection()}>
				{#if !library.allSelected}
					<Button variant="ghost" onclick={() => library.toggleAll()}
						>{m.common_select_all()}</Button
					>
				{/if}
				<Button
					variant="outline"
					disabled={Boolean(unavailable || tooMany)}
					title={unavailable || tooMany || undefined}
					onclick={() => commands.useInPost(chosen.map((item) => item.id))}
				>
					<ThemeIcon role="compose" class="size-4" />{m.media_use_in_post()}
				</Button>
				<MediaTagPicker
					tags={library.tags}
					selectedIds={chosenTags.all}
					mixedIds={chosenTags.some}
					canEdit
					size="default"
					label={m.common_tags()}
					onToggle={(tagID, on) =>
						commands.setTag(
							chosen.map((item) => item.id),
							tagID,
							on
						)}
					onCreate={(name) =>
						commands.createTag(
							name,
							chosen.map((item) => item.id)
						)}
				/>
				<Button
					variant="outline"
					onclick={() =>
						void commands.setFavorite(
							chosen.map((item) => item.id),
							!allFavorites
						)}
				>
					<ThemeIcon role="favorite" class="size-4" />{allFavorites
						? m.media_unfavorite()
						: m.media_favorite()}
				</Button>
				<Button
					variant="outline"
					class="text-destructive"
					onclick={() => void moveToTrash(chosen)}
					data-testid="media-delete-chosen"
				>
					<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
				</Button>
			</SelectionBar>
		{:else}
			<MediaToolbar
				{library}
				{first}
				{canEdit}
				{canUpload}
				onmeasures={() => (measuresOpen = true)}
				ontags={() => (tagsOpen = true)}
				onupload={() => openUpload()}
			/>
		{/if}

		{#if trash}
			<PageNote>{m.media_lifecycle_trash_body()}</PageNote>
		{:else if discovery.lifecycleView === 'temporary'}
			<PageNote>{m.media_lifecycle_temporary_body()}</PageNote>
		{/if}
		<p class="sr-only" role="status">
			{library.list.isFetching && !library.initialLoading ? m.common_loading() : searched}
		</p>
		{#if listError}
			<InlineNotice tone="error" message={listError}>
				{#snippet actions()}{@render retry(() => void library.list.refetch())}{/snippet}
			</InlineNotice>
		{/if}

		{#if library.items.length}
			{#if discovery.layout === 'list'}
				<MediaTable
					{library}
					{canEdit}
					{tagNames}
					actions={actionsFor}
					{formatDate}
					onopen={(media) => open(media)}
				/>
			{:else}
				<CardGrid.Root data-pictures data-testid="media-grid">
					{#each library.items as media (media.id)}
						<MediaCard
							{media}
							tagNames={tagNames(media)}
							selecting={library.selecting}
							selected={library.selection.has(media.id)}
							{canEdit}
							actions={actionsFor(media)}
							{formatDate}
							onopen={() => open(media)}
							onselect={(range) => library.toggleSelected(media.id, range)}
							onfavorite={() => void commands.toggleFavorite(media)}
							onretry={() => void commands.retryAnalysis(media)}
						/>
					{/each}
				</CardGrid.Root>
			{/if}
			<Pager
				label={m.media_pagination()}
				offset={library.page * MEDIA_PAGE_SIZE}
				size={MEDIA_PAGE_SIZE}
				shown={library.items.length}
				total={library.total}
				onoffset={(offset) => library.goToPage(offset / MEDIA_PAGE_SIZE)}
			/>
		{:else if library.list.data}
			{#if library.filtered}
				<EmptyState
					themeIconRole="search"
					title={m.media_empty_filtered_title()}
					actionLabel={m.common_clear_filters()}
					onAction={() => library.resetFilters()}
				/>
			{:else if library.page > 0 && library.total > 0}
				<EmptyState
					themeIconRole="image"
					title={m.media_empty_page_title()}
					actionLabel={m.common_previous()}
					onAction={() => library.goToPage(Math.max(0, library.totalPages - 1))}
				/>
			{:else if first}
				<EmptyState
					themeIconRole="image"
					title={m.media_empty_title()}
					description={canUpload ? m.media_empty_library_body() : undefined}
					actionLabel={canUpload ? m.media_picker_add_media() : undefined}
					onAction={canUpload ? () => openUpload() : undefined}
					primary
					size="lg"
				/>
			{:else}
				<EmptyState
					themeIconRole={trash ? 'delete' : 'time'}
					title={trash ? m.common_trash_is_empty() : m.media_temporary_empty()}
				/>
			{/if}
		{/if}
	</div>
</PageContainer>

<MediaDrawer
	media={opened}
	workspaceId={library.workspaceID}
	{commands}
	actions={actionsFor}
	tags={library.tags}
	{canEdit}
	{blocked}
	{timeZone}
	{formatDate}
	place={opened && library.items.length > 1
		? m.media_position({ index: openedIndex + 1, total: library.items.length })
		: ''}
	onclose={close}
	onprevious={neighbour(-1)}
	onnext={neighbour(1)}
	onreplace={(media, file) => void replace(media, file)}
	ondelete={(media) => void moveToTrash([media])}
/>
{#if measuresOpen}
	<MediaMeasuresDrawer
		bind:open={measuresOpen}
		value={discovery}
		onapply={(measures) => library.update(measures)}
	/>
{/if}
<MediaTagsDrawer
	bind:open={tagsOpen}
	workspaceId={library.workspaceID}
	tags={library.tags}
	onchanged={async () => {
		await library.tagsQuery.refetch();
		library.pruneTagFilter();
	}}
/>
<MediaUploadDrawer
	bind:open={uploadOpen}
	workspaceId={library.workspaceID}
	tagId={commands.uploadTagID()}
	initialFiles={droppedFiles}
	onInitialFilesConsumed={() => (droppedFiles = [])}
	onUploaded={(results) => commands.uploaded(results.length)}
/>
<RenameDialog
	bind:open={renameOpen}
	title={m.media_rename()}
	description={m.media_rename_body()}
	label={m.media_filename()}
	initialValue={renaming?.original_filename ?? ''}
	onConfirm={async (filename) => {
		if (renaming) await commands.rename(renaming, filename);
	}}
/>
