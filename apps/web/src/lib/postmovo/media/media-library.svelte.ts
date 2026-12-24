/**
 * Media Library discovery: the filters, search, sort, layout and page the
 * reader chose, the cached queries that answer them, and the selection.
 *
 * The query cache owns the data (`@openpost/query-catalog` keys); this module
 * owns only what the reader picked. Discovery, selection and the open item
 * reset whenever the actor or Workspace changes, because they are derived from
 * that scope.
 */
import { createQuery, keepPreviousData, type CreateQueryResult } from '@tanstack/svelte-query';
import { SvelteSet } from 'svelte/reactivity';
import {
	mediaListQueryOptions,
	mediaQueryKeys,
	mediaTagsQueryOptions,
	type MediaListResult,
	type MediaTagList
} from '@openpost/query-catalog';
import { mediaQueryAPI } from '#lib/query/media.ts';
import { clampMediaPage } from '#lib/media-pagination.ts';
import { isVideo, normalizeMediaItem, type MediaItem } from '#lib/media-presentation.ts';
import type { MediaTag } from '#lib/media-tags.ts';

export type MediaLifecycleView = 'library' | 'temporary' | 'trash';
export type MediaLayout = 'grid' | 'list';
export type MediaSort = 'newest' | 'oldest' | 'name' | 'size' | 'recently_used';

/** Filters beside the tags and favorites, which have their own controls. */
export interface MediaAdvancedFilters {
	usage: 'all' | 'unused';
	mediaType: string;
	source: string;
	aspect: string;
	minWidth: number;
	minHeight: number;
	maxWidth: number;
	maxHeight: number;
	dateFrom: string;
	dateTo: string;
}

export interface MediaDiscovery extends MediaAdvancedFilters {
	lifecycleView: MediaLifecycleView;
	favoritesOnly: boolean;
	sort: MediaSort;
	searchInput: string;
	appliedSearch: string;
	tagIDs: string[];
	untagged: boolean;
	layout: MediaLayout;
	page: number;
}

export interface MediaDiscoverySnapshot extends MediaDiscovery {
	actorID: string;
	workspaceID: string;
}

export const MEDIA_PAGE_SIZE = 40;
const SEARCH_DEBOUNCE_MS = 200;

export function defaultAdvancedFilters(): MediaAdvancedFilters {
	return {
		usage: 'all',
		mediaType: 'all',
		source: 'all',
		aspect: 'all',
		minWidth: 0,
		minHeight: 0,
		maxWidth: 0,
		maxHeight: 0,
		dateFrom: '',
		dateTo: ''
	};
}

function defaultMediaDiscovery(): MediaDiscovery {
	return {
		...defaultAdvancedFilters(),
		lifecycleView: 'library',
		favoritesOnly: false,
		sort: 'newest',
		searchInput: '',
		appliedSearch: '',
		tagIDs: [],
		untagged: false,
		layout: 'grid',
		page: 0
	};
}

export type MediaMeasures = Pick<
	MediaAdvancedFilters,
	'minWidth' | 'minHeight' | 'maxWidth' | 'maxHeight' | 'dateFrom' | 'dateTo'
>;

/** The typed limits of size and date, which the filter menu keeps in a drawer. */
export function measuresOf(filters: MediaMeasures): MediaMeasures {
	const { minWidth, minHeight, maxWidth, maxHeight, dateFrom, dateTo } = filters;
	return { minWidth, minHeight, maxWidth, maxHeight, dateFrom, dateTo };
}

export class MediaLibrary {
	readonly #scope: () => { actorID: string; workspaceID: string };
	#searchTimer: ReturnType<typeof setTimeout> | undefined;

	readonly scopeKey = $derived.by(() => {
		const { actorID, workspaceID } = this.#scope();
		return `${actorID}\u0000${workspaceID}`;
	});
	readonly workspaceID = $derived.by(() => this.#scope().workspaceID);

	/** What the reader chose. Resets to defaults when the actor or Workspace changes. */
	discovery = $derived.by<MediaDiscovery>(() => {
		void this.scopeKey;
		return defaultMediaDiscovery();
	});

	/** Selected media IDs. Resets with the scope and whenever the visible list changes. */
	selection = $derived.by(() => {
		void this.scopeKey;
		void this.viewKey;
		return new SvelteSet<string>();
	});
	readonly selecting = $derived(this.selection.size > 0);
	/** Anchor for Shift-click range selection. */
	#rangeAnchor = '';

	readonly #filters = $derived.by(() => {
		const d = this.discovery;
		return {
			lifecycle: d.lifecycleView,
			filter: d.lifecycleView === 'library' && d.favoritesOnly ? 'favorites' : d.usage,
			sort: d.sort,
			search: d.appliedSearch,
			type: d.mediaType,
			source: d.source,
			tagIds: d.tagIDs,
			untagged: d.untagged,
			aspect: d.aspect,
			minWidth: d.minWidth,
			minHeight: d.minHeight,
			maxWidth: d.maxWidth,
			maxHeight: d.maxHeight,
			dateFrom: d.dateFrom,
			dateTo: d.dateTo,
			limit: MEDIA_PAGE_SIZE
		};
	});

	readonly #filterKey = $derived(JSON.stringify([this.workspaceID, this.#filters]));
	readonly page = $derived(this.discovery.page);
	/** Identifies the visible list; selection resets when it changes. */
	readonly viewKey = $derived(`${this.#filterKey}\u0000${this.page}`);

	readonly list: CreateQueryResult<MediaListResult, unknown>;
	readonly tagsQuery: CreateQueryResult<MediaTagList, unknown>;

	// Arrow bodies: the queries are created in the constructor, after field initializers.
	readonly items = $derived.by<MediaItem[]>(() =>
		(this.list.data?.media ?? []).map((item) => normalizeMediaItem(item))
	);
	readonly total = $derived.by(() => this.list.data?.total ?? 0);
	readonly totalPages = $derived(Math.ceil(this.total / MEDIA_PAGE_SIZE));
	readonly tags = $derived.by<MediaTag[]>(() => this.tagsQuery.data?.tags ?? []);
	readonly canEdit = $derived.by(() => Boolean(this.tagsQuery.data?.can_edit));
	/** The first load for this scope has not answered yet. */
	readonly initialLoading = $derived.by(
		() =>
			Boolean(this.workspaceID) &&
			((this.list.isPending && !this.list.isError) ||
				(this.tagsQuery.isPending && !this.tagsQuery.isError))
	);

	/** How many limits of size and date are set. */
	readonly measureCount = $derived(
		Object.values(measuresOf(this.discovery)).filter(Boolean).length
	);
	readonly filtered = $derived.by(() => {
		const d = this.discovery;
		return (
			this.measureCount > 0 ||
			[d.usage, d.mediaType, d.source, d.aspect].some((choice) => choice !== 'all') ||
			(d.favoritesOnly && d.lifecycleView === 'library') ||
			d.tagIDs.length > 0 ||
			d.untagged ||
			Boolean(d.appliedSearch)
		);
	});

	readonly allSelected = $derived(
		this.items.length > 0 && this.items.every((item) => this.selection.has(item.id))
	);

	constructor(scope: () => { actorID: string; workspaceID: string }) {
		this.#scope = scope;
		this.list = createQuery(() => {
			const workspaceID = this.workspaceID;
			const options = mediaListQueryOptions(mediaQueryAPI, workspaceID, {
				...this.#filters,
				offset: this.page * MEDIA_PAGE_SIZE
			});
			const workspacePrefix = JSON.stringify(mediaQueryKeys.lists(workspaceID)).slice(0, -1);
			return {
				...options,
				// Keep the previous page on screen while the next one loads, but never
				// across Workspaces.
				placeholderData: (
					previous: MediaListResult | undefined,
					query?: { queryKey: readonly unknown[] }
				) =>
					query && JSON.stringify(query.queryKey).startsWith(workspacePrefix)
						? keepPreviousData(previous)
						: undefined,
				refetchInterval: (query: { state: { data?: MediaListResult } }) =>
					!this.selecting &&
					(query.state.data?.media ?? []).some(
						(item) =>
							isVideo(item.mime_type) &&
							(item.processing_status === 'processing' || item.analysis_status === 'pending')
					)
						? 2500
						: false
			};
		});

		this.tagsQuery = createQuery(() => mediaTagsQueryOptions(mediaQueryAPI, this.workspaceID));
	}

	/**
	 * Moves back to the last page when a mutation emptied the current one.
	 * Mutations call it after their refetch settles.
	 */
	clampPage(): void {
		const data = this.list.data;
		if (!data || this.list.isPlaceholderData) return;
		const page = clampMediaPage(this.discovery.page, data.total, MEDIA_PAGE_SIZE);
		if (page !== this.discovery.page) this.discovery = { ...this.discovery, page };
	}

	/** Applies a change; anything but layout or page also returns to the first page. */
	update(patch: Partial<MediaDiscovery>): void {
		const next = { ...this.discovery, ...patch };
		if (Object.keys(patch).some((key) => key !== 'layout' && key !== 'page')) {
			next.page = patch.page ?? 0;
		}
		this.discovery = next;
	}

	/** Filters as you type, after a short pause. */
	setSearch(value: string): void {
		this.discovery = { ...this.discovery, searchInput: value };
		clearTimeout(this.#searchTimer);
		this.#searchTimer = setTimeout(() => this.applySearch(), SEARCH_DEBOUNCE_MS);
	}

	applySearch(): void {
		clearTimeout(this.#searchTimer);
		const appliedSearch = this.discovery.searchInput.trim();
		if (appliedSearch === this.discovery.appliedSearch) return;
		this.update({ appliedSearch });
	}

	clearSearch(): void {
		clearTimeout(this.#searchTimer);
		this.update({ searchInput: '', appliedSearch: '' });
	}

	resetFilters(): void {
		clearTimeout(this.#searchTimer);
		const { lifecycleView, sort, layout } = this.discovery;
		this.discovery = { ...defaultMediaDiscovery(), lifecycleView, sort, layout };
	}

	goToPage(page: number): void {
		if (page < 0 || page >= this.totalPages) return;
		this.update({ page });
	}

	/** Drops tag filters that no longer exist, for example after a tag is deleted. */
	pruneTagFilter(): void {
		const known = new Set(this.tags.map((tag) => tag.id));
		const tagIDs = this.discovery.tagIDs.filter((id) => known.has(id));
		if (tagIDs.length !== this.discovery.tagIDs.length) this.update({ tagIDs });
	}

	snapshot(actorID: string): MediaDiscoverySnapshot {
		return {
			...this.discovery,
			tagIDs: [...this.discovery.tagIDs],
			actorID,
			workspaceID: this.workspaceID
		};
	}

	restore(saved: MediaDiscoverySnapshot | undefined, actorID: string): boolean {
		if (!saved?.actorID || saved.actorID !== actorID) return false;
		if (!saved.workspaceID || saved.workspaceID !== this.workspaceID) return false;
		const { actorID: _actor, workspaceID: _workspace, ...discovery } = saved;
		this.discovery = { ...defaultMediaDiscovery(), ...discovery, tagIDs: [...discovery.tagIDs] };
		return true;
	}

	clearSelection(): void {
		this.selection.clear();
		this.#rangeAnchor = '';
	}

	/** Replaces the choice, as the checkboxes of the table do. */
	select(ids: readonly string[]): void {
		for (const id of this.selection) if (!ids.includes(id)) this.selection.delete(id);
		for (const id of ids) this.selection.add(id);
	}

	/** Toggles one item; with `range`, selects every item between the anchor and this one. */
	toggleSelected(mediaID: string, range = false): void {
		const anchorIndex = this.items.findIndex((item) => item.id === this.#rangeAnchor);
		const index = this.items.findIndex((item) => item.id === mediaID);
		if (range && anchorIndex >= 0 && index >= 0) {
			const [start, end] = anchorIndex < index ? [anchorIndex, index] : [index, anchorIndex];
			for (const item of this.items.slice(start, end + 1)) this.selection.add(item.id);
		} else if (this.selection.has(mediaID)) {
			this.selection.delete(mediaID);
		} else {
			this.selection.add(mediaID);
		}
		this.#rangeAnchor = mediaID;
	}

	toggleAll(): void {
		if (this.allSelected) {
			for (const item of this.items) this.selection.delete(item.id);
		} else {
			for (const item of this.items) this.selection.add(item.id);
		}
	}

	selectedItems(): MediaItem[] {
		return this.items.filter((item) => this.selection.has(item.id));
	}

	dispose(): void {
		clearTimeout(this.#searchTimer);
	}
}
