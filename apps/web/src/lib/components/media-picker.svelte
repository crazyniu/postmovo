<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { untrack } from 'svelte';
	import { fade } from 'svelte/transition';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Popover from '@openpost/ui/components/popover';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Tabs, TabsList, TabsTrigger } from '@openpost/ui/components/tabs';
	import AppSelect from '#lib/components/app-select.svelte';
	import MediaTagFilter from '#lib/components/media-tag-filter.svelte';
	import PageLoading from '#lib/components/page-loading.svelte';
	import MediaAcquisitionPanel from './media-acquisition-panel.svelte';
	import MediaThumbnail from './media-thumbnail.svelte';
	import type { MediaUploadResult } from '#lib/media-upload-client.ts';
	import { queryLibraryMedia, type LibraryMediaItem } from '#lib/query/media.ts';
	import { mediaQueryKeys } from '@openpost/query-catalog';
	import { queryClient } from '#lib/query/client.ts';
	import { listMediaTags, type MediaTag } from '#lib/media-tags.ts';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { toUserMessage } from '#lib/errors.ts';
	// PostMovo fork: offer stock media only where its feature area is shown.
	import { createQuery } from '@tanstack/svelte-query';
	import { stockProvidersQueryOptions } from '@openpost/query-catalog';
	import { mediaQueryAPI } from '#lib/query/media.ts';
	import { featureVisibilityQueryOptions } from '#lib/postmovo/shell.ts';
	import { settingsSectionShown } from '#lib/postmovo/settings-areas.ts';
	import type { VideoConstraint } from '#lib/video/types.ts';

	let {
		open = $bindable(false),
		workspaceId,
		currentSelection = [],
		accept = ['image/*', 'video/*'],
		maxSelection = 4,
		multiple = true,
		title = m.media_picker_add_media(),
		compactNavigation = false,
		initialMode = 'library',
		initialFiles = [],
		autoConfirmUploads = false,
		videoConstraints = [],
		onConfirm,
		onInitialFilesConsumed,
		services = {
			listMedia: queryLibraryMedia,
			listTags: listMediaTags
		}
	}: {
		open?: boolean;
		workspaceId: string;
		currentSelection?: string[];
		accept?: string[];
		maxSelection?: number;
		multiple?: boolean;
		title?: string;
		compactNavigation?: boolean;
		initialMode?: 'library' | 'upload';
		initialFiles?: File[];
		autoConfirmUploads?: boolean;
		videoConstraints?: VideoConstraint[];
		onConfirm: (
			mediaIDs: string[],
			media: LibraryMediaItem[]
		) => void | boolean | Promise<void | boolean>;
		onInitialFilesConsumed?: () => void;
		services?: {
			listMedia: typeof queryLibraryMedia;
			listTags: typeof listMediaTags;
		};
	} = $props();

	let media = $state<LibraryMediaItem[]>([]);
	let selectedIDs = $state.raw<string[]>([]);
	let search = $state('');
	let loading = $state(true);
	let actionLoading = $state(false);
	let error = $state('');
	let loadedForWorkspace = $state('');
	let pickerMode = $state<'library' | 'device' | 'stock'>('library');
	let tags = $state<MediaTag[]>([]);
	let selectedTagIDs = $state.raw<string[]>([]);
	let showUntagged = $state(false);
	let mediaType = $state<'all' | 'image' | 'video' | 'audio'>('all');
	const activeLibraryFilterCount = $derived(
		(mediaType === 'all' ? 0 : 1) + selectedTagIDs.length + (showUntagged ? 1 : 0)
	);
	let sort = $state<'newest' | 'oldest' | 'name' | 'size' | 'recently_used'>('newest');
	// PostMovo fork: stock needs its feature area and a configured provider (an
	// error keeps it, so the stock panel can explain).
	const featureVisibility = createQuery(() => featureVisibilityQueryOptions());
	const stockShown = $derived(
		settingsSectionShown('stock_media', featureVisibility.data?.hidden ?? undefined)
	);
	const stockProviders = createQuery(() => ({
		...stockProvidersQueryOptions(mediaQueryAPI),
		enabled: open && stockShown
	}));
	const stockConfigured = $derived(
		stockProviders.isError || (stockProviders.data?.providers?.length ?? 0) > 0
	);
	const canUseStock = $derived(
		stockShown && stockConfigured && (mimeTypeAllowed('image') || mimeTypeAllowed('video'))
	);
	const desktopNavigation = new MediaQuery('min-width: 64rem');
	const useCompactNavigation = $derived(compactNavigation && !desktopNavigation.current);
	const typeFilters = $derived(
		[
			{ value: 'image' as const, label: m.common_images(), allowed: mimeTypeAllowed('image') },
			{ value: 'video' as const, label: m.common_videos(), allowed: mimeTypeAllowed('video') },
			{ value: 'audio' as const, label: m.common_audio(), allowed: mimeTypeAllowed('audio') }
		].filter((item) => item.allowed)
	);
	const emptyTitle = $derived(search.trim() ? m.media_picker_no_match() : m.media_empty_title());
	const emptyBody = $derived(
		search.trim()
			? m.media_picker_no_match_body()
			: selectedTagIDs.length > 0 || showUntagged || mediaType !== 'all'
				? m.media_empty_filtered_body()
				: m.media_empty_library_body()
	);

	function initializePicker(): void {
		untrack(() => {
			selectedIDs = [...currentSelection];
			error = '';
			pickerMode = initialFiles.length > 0 || initialMode === 'upload' ? 'device' : 'library';
			if (loadedForWorkspace !== workspaceId) {
				media = [];
				selectedTagIDs = [];
				showUntagged = false;
				mediaType = 'all';
			}
			void Promise.all([loadMedia(), loadTags()]);
		});
	}

	function selectPickerMode(nextMode: typeof pickerMode): void {
		pickerMode = nextMode;
		if (nextMode === 'library') void loadMedia();
	}

	async function loadTags(): Promise<void> {
		if (!workspaceId) return;
		try {
			const result = await services.listTags(workspaceId);
			tags = result.tags;
			const validIDs = new Set(result.tags.map((tag) => tag.id));
			const nextSelected = selectedTagIDs.filter((id) => validIDs.has(id));
			if (nextSelected.length !== selectedTagIDs.length) {
				selectedTagIDs = nextSelected;
				void loadMedia();
			}
		} catch (cause) {
			error = toUserMessage(cause, m.media_picker_load_failed());
		}
	}

	function changeTagFilters(tagIDs: string[], untagged: boolean): void {
		selectedTagIDs = tagIDs;
		showUntagged = untagged;
		void loadMedia();
	}

	function uploadTagID(): string | undefined {
		if (!showUntagged && selectedTagIDs.length === 1) return selectedTagIDs[0];
		return undefined;
	}

	async function loadMedia(): Promise<void> {
		if (!workspaceId) return;
		loading = true;
		error = '';
		try {
			const allowsImages = accept.some((mime) => mime === 'image/*' || mime.startsWith('image/'));
			const allowsVideos = accept.some((mime) => mime === 'video/*' || mime.startsWith('video/'));
			const allowsAudio = accept.some((mime) => mime === 'audio/*' || mime.startsWith('audio/'));
			const allowedTypeCount = [allowsImages, allowsVideos, allowsAudio].filter(Boolean).length;
			const requestedType =
				mediaType !== 'all'
					? mediaType
					: allowedTypeCount !== 1
						? 'all'
						: allowsVideos
							? 'video'
							: allowsAudio
								? 'audio'
								: 'image';
			media = (
				await services.listMedia(workspaceId, search, requestedType, {
					tagIds: selectedTagIDs,
					untagged: showUntagged,
					sort
				})
			).filter((item) => mimeAllowed(item.mime_type));
			loadedForWorkspace = workspaceId;
		} catch (cause) {
			error = toUserMessage(cause, m.media_picker_load_failed());
		} finally {
			loading = false;
		}
	}

	function mimeAllowed(mime: string): boolean {
		return accept.some((accepted) =>
			accepted.endsWith('/*') ? mime.startsWith(accepted.slice(0, -1)) : mime === accepted
		);
	}

	function mimeTypeAllowed(type: 'image' | 'video' | 'audio'): boolean {
		return accept.some((accepted) => accepted === `${type}/*` || accepted.startsWith(`${type}/`));
	}

	function toggleMedia(id: string): void {
		const candidate = media.find((item) => item.id === id);
		if (
			candidate?.mime_type.startsWith('video/') &&
			(candidate.processing_status !== 'ready' || candidate.analysis_status !== 'ready')
		) {
			error =
				candidate.analysis_error ||
				(candidate.analysis_status === 'failed'
					? m.media_video_processing_failed()
					: m.video_upload_processing());
			return;
		}
		if (selectedIDs.includes(id)) {
			selectedIDs = selectedIDs.filter((item) => item !== id);
			return;
		}
		if (!multiple) {
			selectedIDs = [id];
			return;
		}
		if (selectedIDs.length >= maxSelection) {
			error = m.media_picker_selection_limit({ maximum: maxSelection });
			return;
		}
		selectedIDs = [...selectedIDs, id];
	}

	async function confirm(): Promise<void> {
		actionLoading = true;
		error = '';
		try {
			const confirmed = await onConfirm(
				selectedIDs,
				selectedIDs
					.map((id) => media.find((item) => item.id === id))
					.filter((item): item is LibraryMediaItem => Boolean(item))
			);
			if (confirmed === false) {
				error = m.media_picker_add_failed();
				return;
			}
			open = false;
		} catch (cause) {
			error = toUserMessage(cause, m.media_picker_add_failed());
		} finally {
			actionLoading = false;
		}
	}

	async function handleUploaded(results: MediaUploadResult[]): Promise<void> {
		await queryClient.invalidateQueries({ queryKey: mediaQueryKeys.lists(workspaceId) });
		await Promise.all([loadMedia(), loadTags()]);
		const uploadedIDs = results.map((item) => item.id).filter(Boolean);
		selectedIDs = multiple
			? [...new Set([...selectedIDs, ...uploadedIDs])].slice(0, maxSelection)
			: uploadedIDs.slice(0, 1);
		if (!autoConfirmUploads) {
			return;
		}
		const confirmed = await onConfirm(
			selectedIDs,
			selectedIDs
				.map((id) => media.find((item) => item.id === id))
				.filter((item): item is LibraryMediaItem => Boolean(item))
		);
		if (confirmed === false) {
			error = m.media_picker_add_failed();
			return;
		}
		open = false;
		return;
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		mobileLayout="fullscreen"
		class="flex flex-col gap-0 p-0 sm:h-[min(760px,calc(100dvh-2rem))] sm:max-w-5xl"
	>
		<div class="media-picker-initializer contents" {@attach initializePicker}></div>
		<Dialog.Header class="border-b px-4 py-3 pe-14">
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>
				{m.media_picker_selected_count({
					selected: selectedIDs.length,
					maximum: maxSelection
				})}
			</Dialog.Description>
		</Dialog.Header>
		<div
			class="flex shrink-0 items-center gap-1 border-b bg-muted/10 px-3 py-2 sm:px-4"
			role="group"
			aria-label={m.media_source()}
		>
			<Tabs
				value={pickerMode}
				onValueChange={(value) => selectPickerMode(value as typeof pickerMode)}
				class="min-w-0 flex-1"
			>
				<TabsList
					class="w-full min-w-0 justify-start gap-1 overflow-x-auto"
					aria-label={m.media_source()}
				>
					<TabsTrigger value="library" class="min-h-11 flex-none px-3 sm:min-h-0">
						<ThemeIcon role="media" />
						{m.media_picker_library()}
					</TabsTrigger>
					<TabsTrigger
						value="device"
						class="min-h-11 flex-none px-3 sm:min-h-0"
						disabled={actionLoading || selectedIDs.length >= maxSelection}
					>
						<ThemeIcon role="upload" />
						{m.media_upload_device()}
					</TabsTrigger>
					{#if !useCompactNavigation && canUseStock}
						<TabsTrigger
							value="stock"
							class="min-h-11 flex-none px-3 sm:min-h-0"
							disabled={actionLoading || selectedIDs.length >= maxSelection}
						>
							<ThemeIcon role="image" />
							{m.stock_media()}
						</TabsTrigger>
					{/if}
				</TabsList>
			</Tabs>
			{#if useCompactNavigation && canUseStock}
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="outline"
								size="icon"
								class="size-11 shrink-0 shadow-none sm:size-9"
								aria-label={m.sidebar_more()}
							>
								<ThemeIcon role="more-horizontal" />
							</Button>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content class="w-56" align="end">
						<DropdownMenu.Item
							disabled={actionLoading || selectedIDs.length >= maxSelection}
							onclick={() => selectPickerMode('stock')}
						>
							<ThemeIcon role="image" class="size-4" />
							{m.common_search_stock_media()}
						</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			{/if}
		</div>

		{#if pickerMode === 'library'}
			<div class="min-h-0 flex-1 overflow-y-auto px-4 py-3">
				<form
					class="mb-3 flex gap-2"
					onsubmit={(event) => {
						event.preventDefault();
						void loadMedia();
					}}
				>
					<div class="relative min-w-0 flex-1">
						{#if loading}
							<ProtectedIcon
								icon="loading"
								class="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-muted-foreground motion-reduce:animate-none"
							/>
						{:else}
							<ThemeIcon
								role="search"
								class="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
							/>
						{/if}
						<Input
							bind:value={search}
							type="search"
							enterkeyhint="search"
							class="ps-9"
							placeholder={m.image_editor_search_media()}
							aria-label={m.image_editor_search_media()}
						/>
					</div>
					<Popover.Root>
						<Popover.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									type="button"
									variant="outline"
									aria-label={m.common_filters()}
									class="shrink-0 gap-1.5"
								>
									<ThemeIcon role="filter" class="size-4" />
									<span class="hidden sm:inline">{m.common_filters()}</span>
									{#if activeLibraryFilterCount > 0}<span
											class="rounded-full bg-muted px-1.5 text-xs tabular-nums"
											>{activeLibraryFilterCount}</span
										>{/if}
								</Button>
							{/snippet}
						</Popover.Trigger>
						<Popover.Content align="end" class="w-80 space-y-4">
							{#if typeFilters.length > 1}
								<div class="space-y-1.5">
									<p class="text-sm font-medium">{m.media_type()}</p>
									<div class="flex flex-wrap gap-1" role="group" aria-label={m.media_type()}>
										{#each [{ value: 'all' as const, label: m.media_all_types() }, ...typeFilters] as typeFilter (typeFilter.value)}
											<Button
												variant={mediaType === typeFilter.value ? 'secondary' : 'ghost'}
												size="sm"
												class="min-w-11 shrink-0 rounded-full"
												aria-pressed={mediaType === typeFilter.value}
												onclick={() => {
													mediaType = typeFilter.value;
													void loadMedia();
												}}
											>
												{typeFilter.label}
											</Button>
										{/each}
									</div>
								</div>
							{/if}
							<div class="space-y-1.5">
								<p class="text-sm font-medium">{m.media_filter_by_tag()}</p>
								<MediaTagFilter
									{tags}
									selectedIds={selectedTagIDs}
									untagged={showUntagged}
									onChange={changeTagFilters}
								/>
							</div>
							<div class="space-y-1.5">
								<p class="text-sm font-medium">{m.common_sort_by()}</p>
								<AppSelect
									value={sort}
									ariaLabel={m.common_sort_by()}
									onValueChange={(value) => {
										sort = value as typeof sort;
										void loadMedia();
									}}
									options={[
										{ value: 'newest', label: m.common_newest() },
										{ value: 'oldest', label: m.media_sort_oldest() },
										{ value: 'name', label: m.media_sort_name() },
										{ value: 'size', label: m.media_sort_size() },
										{ value: 'recently_used', label: m.media_recently_used() }
									]}
								/>
							</div>
						</Popover.Content>
					</Popover.Root>
				</form>
				{#if loading && media.length === 0}
					<PageLoading layout="gallery" label={m.media_picker_loading()} items={8} />
				{:else if media.length === 0}
					<div
						class="flex min-h-48 flex-col items-center justify-center rounded-xl border border-dashed px-4 text-center"
					>
						<ThemeIcon role="image" class="mb-3 size-8 text-muted-foreground" />
						<p class="font-medium">{emptyTitle}</p>
						<p class="mt-1 text-sm text-muted-foreground">{emptyBody}</p>
					</div>
				{:else}
					<div class="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-2">
						{#each media as item (item.id)}
							<button
								type="button"
								class="group relative aspect-square overflow-hidden rounded-lg border bg-muted text-start focus-visible:ring-2 focus-visible:ring-ring {selectedIDs.includes(
									item.id
								)
									? 'ring-2 ring-primary'
									: ''}"
								onclick={() => toggleMedia(item.id)}
								aria-pressed={selectedIDs.includes(item.id)}
								aria-label={m.media_select_item({ name: item.original_filename })}
							>
								{#if item.mime_type.startsWith('video/') || item.mime_type.startsWith('image/')}
									<MediaThumbnail
										{item}
										fallbackAlt={item.original_filename}
										still={item.mime_type.startsWith('image/')
											? `/media/${item.id}/thumb/md`
											: undefined}
										class="size-full object-cover transition-transform group-hover:scale-[1.02]"
									>
										{#snippet noStill()}
											<div class="flex size-full items-center justify-center">
												{#if item.processing_status === 'processing'}
													<ProtectedIcon
														icon="loading"
														class="size-6 animate-spin text-muted-foreground motion-reduce:animate-none"
													/>
												{:else}
													<ThemeIcon role="video" class="size-7 text-muted-foreground" />
												{/if}
											</div>
										{/snippet}
									</MediaThumbnail>
									{#if item.mime_type.startsWith('video/')}
										<span
											class="absolute start-2 bottom-2 flex size-7 items-center justify-center rounded-full bg-background/90 shadow-sm"
											aria-hidden="true"
										>
											<ThemeIcon role="video" class="size-3.5" />
										</span>
									{/if}
								{:else}
									<div class="flex size-full flex-col items-center justify-center gap-2 p-2">
										<ProtectedIcon icon="media-audio" class="size-7 text-muted-foreground" />
										<span class="line-clamp-2 text-center text-xs text-muted-foreground">
											{item.original_filename}
										</span>
									</div>
								{/if}
								{#if selectedIDs.includes(item.id)}
									<span
										class="absolute end-2 top-2 flex size-7 items-center justify-center rounded-full bg-primary text-primary-foreground shadow"
									>
										<ThemeIcon role="check" class="size-4" />
									</span>
									<span
										class="absolute end-2 bottom-2 rounded bg-background/90 px-2 py-1 text-xs font-medium"
									>
										{selectedIDs.indexOf(item.id) + 1}
									</span>
								{/if}
							</button>
						{/each}
					</div>
				{/if}
			</div>
		{:else}
			<div
				class="min-h-0 flex-1 overflow-y-auto bg-gradient-to-b from-muted/5 to-transparent p-4 sm:p-5"
			>
				{#key pickerMode}
					<div transition:fade={{ duration: 150 }}>
						<MediaAcquisitionPanel
							mode={pickerMode}
							{workspaceId}
							{accept}
							maxFiles={Math.max(1, maxSelection - selectedIDs.length)}
							tagId={uploadTagID()}
							{videoConstraints}
							{initialFiles}
							{onInitialFilesConsumed}
							onUploaded={handleUploaded}
						/>
					</div>
				{/key}
			</div>
		{/if}
		{#if pickerMode === 'library' || selectedIDs.length > 0}
			{#if error}
				<div
					class="mx-4 mb-2 rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive"
					role="alert"
				>
					{error}
				</div>
			{/if}
			<div class="flex flex-col-reverse gap-2 border-t px-4 py-3 sm:flex-row sm:justify-end">
				<Button variant="ghost" onclick={() => (open = false)}>{m.common_cancel()}</Button>
				<Button onclick={confirm} disabled={actionLoading || selectedIDs.length === 0}>
					{#if actionLoading}<ProtectedIcon
							icon="loading"
							class="animate-spin motion-reduce:animate-none"
						/>{/if}
					{m.media_picker_add_media()}
				</Button>
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>
