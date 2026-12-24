<script lang="ts">
	// The workspace's short links. A link's numbers and the report about all of
	// them open in a drawer with an address of its own.
	import { goto, replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { onDestroy } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { downloadBlob } from '#lib/download-blob.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ApiButton from '#lib/postmovo/api/api-button.svelte';
	import type { MoreAction } from '#lib/postmovo/kit/actions.ts';
	import DataTable from '#lib/postmovo/kit/data-table.svelte';
	import type { PickOption } from '#lib/postmovo/kit/options.ts';
	import PickMenu from '#lib/postmovo/kit/pick-menu.svelte';
	import type { TableColumn } from '#lib/postmovo/kit/table.ts';
	import { getLibrary, linkLibraryQuery, type TrackedLink } from '#lib/query/tracked-links.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import ClicksDrawer from './clicks-drawer.svelte';
	import { linksCSV } from './csv.ts';
	import { domainChoices, formatClicks, formatDate, shortLabel } from './format.ts';
	import { changeLinkStatus, copyShortLink, linkActions } from './link-actions.ts';
	import LinkDomainsDrawer from './link-domains-drawer.svelte';
	import LinkDrawer from './link-drawer.svelte';
	import LinkEditorDrawer from './link-editor-drawer.svelte';
	import LinkImportDrawer from './link-import-drawer.svelte';
	import LinkQRDialog from './link-qr-dialog.svelte';
	import LinkStatus from './link-status.svelte';
	import { destinationLabel } from './utm.ts';

	let {
		workspaceId,
		opened
	}: {
		workspaceId: string;
		/** A link's id, `clicks` for the report about all links, or nothing. */
		opened: string;
	} = $props();

	const PAGE_SIZE = 50;
	type View = 'standalone' | 'post' | 'all';
	const views: PickOption<View>[] = [
		{ value: 'standalone', label: m.links_library_standalone() },
		{ value: 'post', label: m.links_library_post() },
		{ value: 'all', label: m.common_all() }
	];
	const readView = (value: string | null): View =>
		value === 'post' || value === 'all' ? value : 'standalone';
	const originOf = (next: View) => (next === 'all' ? undefined : next);

	// Not page.url: browser Back to an entry changed by replaceState restores the URL from the
	// last real navigation there, so only the address bar holds the view, search and page.
	const initial = new URL(location.href).searchParams;
	let view = $state(readView(initial.get('origin')));
	let search = $state(initial.get('q') ?? '');
	let applied = $state(initial.get('q') ?? '');
	let offset = $state(Math.max(0, Number(initial.get('offset')) || 0));
	let editorOpen = $state(false);
	let editing = $state.raw<TrackedLink>();
	let qrOpen = $state(false);
	let qrLink = $state.raw<TrackedLink>();
	// Workspace settings link straight to domain setup.
	let domainsOpen = $state(initial.has('domains'));
	let importOpen = $state(false);
	let changing = $state('');
	let exporting = $state(false);
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(searchTimer));

	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit ?? false);
	const query = createQuery(() => ({
		...linkLibraryQuery(workspaceId, {
			q: applied,
			limit: PAGE_SIZE,
			offset,
			origin: originOf(view)
		}),
		placeholderData: keepPreviousData
	}));
	const library = $derived(query.data);
	const hasDomain = $derived(domainChoices(library).length > 0);
	// Without a CNAME target nobody can connect a domain; one connected before stays manageable.
	const ownDomains = $derived(
		Boolean(library && (library.cname || library.domains.some((domain) => !domain.shared)))
	);
	// Once any view has links, the filter stays so switching to an empty view keeps it.
	let seenLinks = $state(false);
	$effect(() => {
		if (library?.total) seenLinks = true;
	});
	// An empty view only shows first-run guidance when the workspace has no links at all.
	const viewEmpty = $derived(
		!seenLinks &&
			view !== 'all' &&
			!applied &&
			!offset &&
			query.isSuccess &&
			!query.isPlaceholderData &&
			!library?.total
	);
	const anyQuery = createQuery(() => ({
		...linkLibraryQuery(workspaceId, { limit: 1 }),
		enabled: Boolean(workspaceId) && viewEmpty
	}));
	const hasLinks = $derived(
		seenLinks ||
			Boolean(library?.total || applied || offset) ||
			(viewEmpty && !!anyQuery.data?.total)
	);
	const initialLoading = $derived(
		Boolean(workspaceId) && (query.isPending || (viewEmpty && anyQuery.isPending))
	);

	/** The address of the list as it stands, with a drawer open beside it or not. */
	function address(drawer = '') {
		const params = new URLSearchParams();
		if (view !== 'standalone') params.set('origin', view);
		if (applied) params.set('q', applied);
		if (offset) params.set('offset', String(offset));
		const path = `/analytics/links${drawer && `/${encodeURIComponent(drawer)}`}`;
		return resolveAppPath(`${path}${params.size ? `?${params}` : ''}`);
	}
	/** A reload restores the same view, search and page. */
	function show(nextSearch: string, nextOffset: number, nextView = view) {
		applied = nextSearch;
		offset = nextOffset;
		view = nextView;
		replaceState(address(opened), page.state);
	}

	// Back closes a drawer, because opening it was a step of its own.
	const openDrawer = (id: string) => void goto(address(id), { reset: false });
	const closeDrawer = () => void goto(address(), { reset: false });
	// Stays while the drawer slides away.
	let lastLinkId = $state('');
	$effect(() => {
		if (opened && opened !== 'clicks') lastLinkId = opened;
	});

	$effect(() => {
		const next = search.trim();
		clearTimeout(searchTimer);
		if (next !== applied) searchTimer = setTimeout(() => show(next, 0), 250);
	});

	/** Links made in the library and imports are standalone, so keep them in view. */
	function showStandalone() {
		if (view === 'post') show(applied, 0, 'standalone');
	}

	function edit(link?: TrackedLink) {
		editing = link;
		editorOpen = true;
	}

	async function exportCSV() {
		if (exporting) return;
		exporting = true;
		try {
			const links: TrackedLink[] = [];
			const q = applied;
			const origin = originOf(view);
			for (;;) {
				const next = await getLibrary(workspaceId, {
					q,
					origin,
					limit: 200,
					offset: links.length
				});
				links.push(...next.links);
				if (next.links.length === 0 || links.length >= next.total) break;
			}
			downloadBlob(new Blob([linksCSV(links)], { type: 'text/csv;charset=utf-8' }), 'links.csv');
		} catch (error) {
			showToast(toUserMessage(error, m.links_export_failed()), 'error');
		} finally {
			exporting = false;
		}
	}

	async function setStatus(link: TrackedLink, status: TrackedLink['status']) {
		if (changing) return;
		changing = link.id;
		await changeLinkStatus(workspaceId, link, status);
		changing = '';
	}

	function actionsFor(link: TrackedLink): MoreAction[] {
		return linkActions(link, {
			canEdit,
			busy: changing === link.id,
			onEdit: () => edit(link),
			onQR: () => {
				qrLink = link;
				qrOpen = true;
			},
			onStatus: (status) => void setStatus(link, status)
		});
	}

	const columns: TableColumn<TrackedLink>[] = [
		{ id: 'link', label: m.postmovo_links_short(), cell: linkCell, fill: true, min: '18rem' },
		{ id: 'tags', label: m.common_tags(), cell: tagsCell, width: '18%' },
		{ id: 'status', label: m.common_status(), cell: statusCell, width: '11%' },
		{
			id: 'created',
			label: m.media_created(),
			text: (link) => formatDate(link.created_at),
			width: '12%'
		},
		{
			id: 'clicks',
			label: m.links_clicks_window(),
			text: (link) => formatClicks(link.clicks),
			end: true,
			width: '14%'
		}
	];
	const nothing = $derived(
		applied || offset
			? m.links_no_matches()
			: view === 'post'
				? m.links_library_post_empty_body()
				: m.links_library_standalone_empty_body()
	);
</script>

{#snippet linkCell(link: TrackedLink)}
	<div class="flex min-w-0 items-center gap-2">
		<div class="min-w-0" data-quiet>
			<button
				type="button"
				class="block max-w-full truncate rounded-sm font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
				onclick={() => openDrawer(link.id)}><bdi>{link.title || shortLabel(link)}</bdi></button
			>
			<p class="truncate text-muted-foreground" title={link.destination}>
				<bdi>{link.title ? shortLabel(link) : destinationLabel(link.destination)}</bdi>
			</p>
		</div>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={`${m.common_copy_link()}: ${shortLabel(link)}`}
			title={m.common_copy_link()}
			onclick={() => void copyShortLink(link)}
		>
			<ThemeIcon role="copy" class="size-4" />
		</Button>
	</div>
{/snippet}
{#snippet tagsCell(link: TrackedLink)}
	<span class="block max-w-48 truncate" title={link.tags.join(', ')}
		><bdi>{link.tags.join(', ') || '–'}</bdi></span
	>
{/snippet}
{#snippet statusCell(link: TrackedLink)}<LinkStatus {link} />{/snippet}

<svelte:head>
	<title>{m.compose_ai_context_links()} - PostMovo</title>
</svelte:head>

<PageContainer
	title={m.compose_ai_context_links()}
	themeIconRole="link"
	loading={initialLoading}
	loadingLayout="list"
>
	<div data-slot="page-stack">
		{#if query.isError}
			<InlineNotice tone="error" message={toUserMessage(query.error, m.links_load_failed())}>
				{#snippet actions()}
					<Button variant="outline" onclick={() => void query.refetch()}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{/if}

		{#if library && hasLinks}
			<Toolbar.Root>
				<Toolbar.Fill>
					<ListSearch
						label={m.links_search()}
						bind:value={search}
						onclear={() => {
							search = '';
							show('', 0);
						}}
						clearLabel={m.posts_clear_search()}
					/>
				</Toolbar.Fill>
				<PickMenu
					label={m.links_library_view()}
					value={view}
					options={views}
					onpick={(next) => view !== next && show(applied, 0, next)}
					testId="links-view"
				/>
				{#if ownDomains}{@render tool(
						'settings',
						m.links_domains(),
						() => (domainsOpen = true)
					)}{/if}
				{#if canEdit && hasDomain}
					{@render tool('upload', m.links_import(), () => {
						showStandalone();
						importOpen = true;
					})}
				{/if}
				{@render tool(
					'download',
					m.settings_audit_export_csv(),
					() => void exportCSV(),
					exporting || !library.total
				)}
				<Button variant="outline" onclick={() => openDrawer('clicks')} data-testid="links-clicks">
					<ThemeIcon role="analytics" class="size-4" />{m.common_clicks()}
				</Button>
				<ApiButton page="links" />
				{#if canEdit && hasDomain}
					<Button variant="focal" onclick={() => edit()} data-testid="links-new">
						<ThemeIcon role="add" class="size-4" />{m.links_new()}
					</Button>
				{:else if library.can_administer && library.cname}
					<Button variant="focal" onclick={() => (domainsOpen = true)}>
						<ThemeIcon role="add" class="size-4" />{m.settings_sso_add_domain()}
					</Button>
				{/if}
			</Toolbar.Root>
			<div aria-busy={query.isPlaceholderData}>
				<DataTable
					label={m.compose_ai_context_links()}
					rows={library.links}
					{columns}
					rowId={(link) => link.id}
					rowName={shortLabel}
					onopen={(link) => openDrawer(link.id)}
					actions={actionsFor}
					muted={(link) => link.status !== 'active'}
					empty={nothing}
					testId="link-library"
					rowTestId="link"
				/>
			</div>
			{#if library.total > PAGE_SIZE || offset > 0}
				<nav class="flex items-center justify-between gap-3" aria-label={m.links_pages()}>
					<p class="text-muted-foreground tabular-nums">
						{m.links_page_range({
							from: formatClicks(library.links.length ? offset + 1 : 0),
							to: formatClicks(offset + library.links.length),
							total: formatClicks(library.total)
						})}
					</p>
					<div class="flex gap-2">
						<Button
							variant="outline"
							disabled={offset === 0}
							onclick={() => show(applied, Math.max(0, offset - PAGE_SIZE))}
							>{m.common_previous()}</Button
						>
						<Button
							variant="outline"
							disabled={offset + library.links.length >= library.total}
							onclick={() => show(applied, offset + PAGE_SIZE)}>{m.common_next()}</Button
						>
					</div>
				</nav>
			{/if}
		{:else if library && !hasDomain}
			<EmptyState
				themeIconRole="link"
				title={m.links_connect_domain()}
				description={!library.cname
					? m.links_domain_unavailable()
					: library.can_administer
						? m.links_connect_domain_body()
						: m.links_domain_admin_only()}
				actionLabel={library.can_administer && library.cname
					? m.settings_sso_add_domain()
					: undefined}
				onAction={() => (domainsOpen = true)}
				variant="muted"
				size="lg"
				primary
			/>
		{:else if library}
			<EmptyState
				themeIconRole="link"
				title={m.links_empty()}
				description={m.links_empty_body()}
				actionLabel={canEdit ? m.links_new() : undefined}
				onAction={() => edit()}
				variant="muted"
				size="lg"
				primary
				actionTestid="links-new"
			/>
		{/if}
	</div>
</PageContainer>

{#snippet tool(icon: ThemeIconRole, label: string, run: () => void, disabled = false)}
	<Button variant="outline" size="icon" aria-label={label} title={label} {disabled} onclick={run}>
		<ThemeIcon role={icon} class="size-4" />
	</Button>
{/snippet}

<ClicksDrawer
	bind:open={() => opened === 'clicks', (open) => !open && closeDrawer()}
	{workspaceId}
	onlink={openDrawer}
/>
{#if lastLinkId}
	<LinkDrawer
		bind:open={() => Boolean(opened) && opened !== 'clicks', (open) => !open && closeDrawer()}
		{workspaceId}
		linkId={lastLinkId}
		{actionsFor}
	/>
{/if}
{#if library}
	<LinkEditorDrawer
		bind:open={editorOpen}
		{workspaceId}
		{library}
		link={editing}
		onsaved={(link, created) => {
			if (created) showStandalone();
			showToast(created ? m.links_created() : m.links_saved(), 'success', {
				description: shortLabel(link),
				actionLabel: created ? m.common_copy_link() : undefined,
				onAction: () => void copyShortLink(link)
			});
		}}
		onmanagedomains={() => (domainsOpen = true)}
	/>
	<LinkQRDialog bind:open={qrOpen} {workspaceId} link={qrLink} />
	{#if ownDomains}
		<LinkDomainsDrawer bind:open={domainsOpen} {workspaceId} {library} />
	{/if}
	<LinkImportDrawer bind:open={importOpen} {workspaceId} {library} />
{/if}
