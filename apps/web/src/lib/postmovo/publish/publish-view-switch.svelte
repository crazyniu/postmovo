<script lang="ts">
	// PostMovo fork: the Posts page's three views, as Zernio's switch: a grid
	// of post cards, a table with each post's numbers, and the calendar. The
	// choice carries the page's filters and is remembered for the workspace.
	import { page } from '$app/state';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { writeLocalStorage } from '#lib/safe-storage.ts';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';
	import Segmented from '../segmented.svelte';

	type View = 'grid' | 'table' | 'calendar';

	let {
		view,
		layoutKey,
		calendar = true
	}: { view: View; layoutKey: string; calendar?: boolean } = $props();
	// The sidebar's Posts link follows the remembered view; upstream's store
	// calls the table "list".
	$effect(() => {
		publicationView.remember(view === 'table' ? 'list' : view);
		if (view !== 'calendar') writeLocalStorage(layoutKey, view);
	});

	const kept = ['workspace_id', 'channel', 'channels', 'tags', 'q', 'platform', 'source'];
	function href(option: View) {
		const params = new URLSearchParams();
		for (const key of kept) {
			const value = page.url.searchParams.get(key);
			if (value) params.set(key, value);
		}
		if (option !== 'calendar') {
			for (const key of ['tab', 'when', 'sort']) {
				const value = page.url.searchParams.get(key);
				if (value) params.set(key, value);
			}
			params.set('view', option);
		}
		const path = option === 'calendar' ? '/calendar' : '/publications';
		return resolveAppPath(`${path}?${params.toString()}`.replace(/\?$/, ''));
	}

	const icons = {
		grid: 'layout',
		table: 'menu',
		calendar: 'calendar'
	} satisfies Record<View, ThemeIconRole>;
	const labels = {
		grid: m.publication_view_grid,
		table: m.workflows_table,
		calendar: m.common_calendar
	} satisfies Record<View, () => string>;
	const options = $derived(
		(['grid', 'table', 'calendar'] as const)
			.filter((id) => calendar || id !== 'calendar')
			.map((id) => ({
				value: id,
				label: labels[id](),
				icon: icons[id],
				href: href(id)
			}))
	);
</script>

<Segmented
	value={view}
	{options}
	label={m.publication_view_label()}
	optionLabels="never"
	testid="publish-view-switch"
	optionTestid="publish-view"
/>
