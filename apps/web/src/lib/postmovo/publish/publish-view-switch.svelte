<script lang="ts">
	// PostMovo fork: Buffer's List and Calendar switch on the Publish header.
	// Upstream's grid view stays out of it.
	import { page } from '$app/state';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';

	let { view }: { view: 'list' | 'calendar' } = $props();
	$effect(() => publicationView.remember(view));

	function href(path: string) {
		const workspace = page.url.searchParams.get('workspace_id');
		const channel = page.url.searchParams.get('channel');
		const params = new URLSearchParams();
		if (workspace) params.set('workspace_id', workspace);
		if (channel) params.set('channel', channel);
		const query = params.toString();
		return resolveAppPath(query ? `${path}?${query}` : path);
	}

	const options: {
		id: 'list' | 'calendar';
		path: string;
		icon: ThemeIconRole;
		label: () => string;
	}[] = [
		{ id: 'list', path: '/publications', icon: 'publications', label: m.common_list },
		{ id: 'calendar', path: '/calendar', icon: 'calendar', label: m.common_calendar }
	];
</script>

<nav aria-label={m.publication_view_label()} class="inline-flex gap-0.5 rounded-lg border p-0.5">
	{#each options as option (option.id)}
		<a
			href={href(option.path)}
			aria-current={view === option.id ? 'page' : undefined}
			class={[
				'inline-flex min-h-9 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11',
				view === option.id
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:text-foreground'
			]}
		>
			<ThemeIcon role={option.icon} class="size-4" />
			<span class="max-sm:sr-only">{option.label()}</span>
		</a>
	{/each}
</nav>
