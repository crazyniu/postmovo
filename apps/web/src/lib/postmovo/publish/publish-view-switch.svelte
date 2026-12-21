<script lang="ts">
	// PostMovo fork: the Posts page's three views, as Zernio's switch: a grid
	// of post cards, a table with each post's numbers, and the calendar. The
	// choice carries the page's filters and is remembered for the workspace.
	import { page } from '$app/state';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { writeLocalStorage } from '#lib/safe-storage.ts';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';

	type View = 'grid' | 'table' | 'calendar';

	let { view, layoutKey }: { view: View; layoutKey: string } = $props();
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

	const options: { id: View; icon: ThemeIconRole; label: () => string }[] = [
		{ id: 'grid', icon: 'layout', label: m.publication_view_grid },
		{ id: 'table', icon: 'menu', label: m.workflows_table },
		{ id: 'calendar', icon: 'calendar', label: m.common_calendar }
	];
</script>

<nav
	aria-label={m.publication_view_label()}
	class="inline-flex gap-0.5 rounded-lg border p-0.5"
	data-testid="publish-view-switch"
>
	{#each options as option (option.id)}
		<a
			href={href(option.id)}
			aria-current={view === option.id ? 'page' : undefined}
			aria-label={option.label()}
			title={option.label()}
			class={[
				'inline-flex size-8 items-center justify-center rounded-md transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11',
				view === option.id
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:text-foreground'
			]}
			data-testid={`publish-view-${option.id}`}
		>
			<ThemeIcon role={option.icon} class="size-4" />
		</a>
	{/each}
</nav>
