<script lang="ts">
	// The row above the files: search, which files, their order and look, and
	// adding new ones.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import ListSearch from '#lib/components/list-search.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import ApiButton from '../api/api-button.svelte';
	import CheckMenu from '../kit/check-menu.svelte';
	import FilterMenu from '../kit/filter-menu.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import Segmented from '../segmented.svelte';
	import {
		defaultAdvancedFilters,
		measuresOf,
		type MediaLibrary,
		type MediaLifecycleView,
		type MediaSort
	} from './media-library.svelte.ts';

	let {
		library,
		first,
		canEdit,
		canUpload,
		onmeasures,
		ontags,
		onupload
	}: {
		library: MediaLibrary;
		/** Nothing is there to search or sort; the page below says how to begin. */
		first: boolean;
		canEdit: boolean;
		canUpload: boolean;
		onmeasures: () => void;
		ontags: () => void;
		onupload: () => void;
	} = $props();

	const d = $derived(library.discovery);
	const places: PickOption<MediaLifecycleView>[] = [
		{ value: 'library', label: m.media_picker_library() },
		{ value: 'temporary', label: m.media_lifecycle_temporary() },
		{ value: 'trash', label: m.common_trash() }
	];
	const sorts: PickOption<MediaSort>[] = [
		{ value: 'newest', label: m.common_newest() },
		{ value: 'oldest', label: m.media_sort_oldest() },
		{ value: 'name', label: m.media_sort_name() },
		{ value: 'size', label: m.media_sort_size() },
		{ value: 'recently_used', label: m.media_recently_used() }
	];
	const looks = [
		{ value: 'grid' as const, label: m.media_grid_view(), icon: 'layout' as const },
		{ value: 'list' as const, label: m.common_list(), icon: 'menu' as const }
	];

	/** A group with one choice, where 'all' means it filters nothing. */
	function single(
		id: 'mediaType' | 'aspect' | 'source',
		label: string,
		options: readonly PickOption[]
	): FilterGroup {
		return {
			id,
			label,
			options,
			single: true,
			chosen: d[id] === 'all' ? [] : [d[id]],
			onchange: ([value = 'all']) => library.update({ [id]: value })
		};
	}
	const groups = $derived<FilterGroup[]>([
		single('mediaType', m.media_type(), [
			{ value: 'image', label: m.common_images() },
			{ value: 'video', label: m.common_videos() },
			{ value: 'audio', label: m.common_audio() }
		]),
		{
			id: 'usage',
			label: m.media_filter_usage(),
			// The server answers one of the two at a time.
			options: [
				...(d.lifecycleView === 'library'
					? [{ value: 'favorites', label: m.common_favorites() }]
					: []),
				{ value: 'unused', label: m.media_filter_unused() }
			],
			single: true,
			chosen:
				d.favoritesOnly && d.lifecycleView === 'library'
					? ['favorites']
					: d.usage === 'unused'
						? ['unused']
						: [],
			onchange: ([value]) =>
				library.update({
					favoritesOnly: value === 'favorites',
					usage: value === 'unused' ? 'unused' : 'all'
				})
		},
		single('aspect', m.common_aspect_ratio(), [
			{ value: 'square', label: m.media_square() },
			{ value: 'portrait', label: m.common_portrait() },
			{ value: 'landscape', label: m.common_landscape() }
		]),
		single('source', m.media_source(), [
			{ value: 'upload', label: m.media_uploads() },
			{ value: 'media_copy', label: m.media_copies() },
			{ value: 'camera', label: m.common_camera() }
		])
	]);
	const measures = $derived({
		label: m.media_dimensions_date(),
		on: library.measureCount > 0,
		run: onmeasures,
		clear: () => library.update(measuresOf(defaultAdvancedFilters()))
	});

	const untagged = 'untagged';
	const tagOptions = $derived<PickOption[]>(
		library.tags.length
			? [
					...library.tags.map((tag) => ({
						value: tag.id,
						label: tag.name,
						count: tag.item_count
					})),
					{ value: untagged, label: m.media_untagged() }
				]
			: []
	);
	/** Files without a tag and files with one never meet in a list. */
	function chooseTags(chosen: string[]) {
		const alone = chosen.includes(untagged) && !d.untagged;
		library.update({
			untagged: alone,
			tagIDs: alone ? [] : chosen.filter((id) => id !== untagged)
		});
	}
</script>

{#snippet manageTags()}
	<DropdownMenu.Item onSelect={ontags}>
		<ThemeIcon role="tag" class="size-4" />{m.media_manage_tags()}
	</DropdownMenu.Item>
{/snippet}

<Toolbar.Root data-testid="media-toolbar">
	<Toolbar.Fill>
		{#if !first}
			<ListSearch
				bind:value={() => d.searchInput, (value) => library.setSearch(value)}
				label={m.media_search_filename_alt()}
				onclear={() => library.clearSearch()}
				clearLabel={m.posts_clear_search()}
			/>
		{/if}
	</Toolbar.Fill>
	<PickMenu
		label={m.media_lifecycle_navigation()}
		value={d.lifecycleView}
		options={places}
		onpick={(lifecycleView) => library.update({ lifecycleView })}
		testId="media-place"
	/>
	{#if !first}
		{#if d.lifecycleView !== 'trash' && (canEdit || library.tags.length > 0)}
			<CheckMenu
				label={m.common_tags()}
				all={m.media_all_tags()}
				options={tagOptions}
				chosen={d.untagged ? [untagged] : d.tagIDs}
				onchange={chooseTags}
				footer={canEdit ? manageTags : undefined}
				testId="media-tags"
			/>
		{/if}
		<FilterMenu {groups} more={measures} testId="media-filter" />
		<PickMenu
			label={m.common_sort_by()}
			prefix={m.postmovo_posts_sort_by()}
			value={d.sort}
			options={sorts}
			onpick={(sort) => library.update({ sort })}
			testId="media-sort"
		/>
		<Segmented
			value={d.layout}
			options={looks}
			label={m.media_layout()}
			optionLabels="never"
			onchange={(layout) => library.update({ layout })}
			optionTestid="media-look"
		/>
	{/if}
	<ApiButton page="media" />
	{#if canUpload && !first}
		<Button variant="focal" onclick={onupload} data-testid="media-add">
			<ThemeIcon role="add" class="size-4" />{m.media_picker_add_media()}
		</Button>
	{/if}
</Toolbar.Root>
