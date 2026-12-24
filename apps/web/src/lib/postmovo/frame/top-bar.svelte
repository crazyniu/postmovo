<script lang="ts">
	// PostMovo fork: the bar over every page from tablet width up: the sidebar's
	// switch, where you are, the search box, and Feedback, Docs and Support.
	import { BookOpen, MessageCircle, PanelLeft, Search } from '@lucide/svelte';
	import { page } from '$app/state';
	import { Button } from '@openpost/ui/components/button';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { commandPalette } from '#lib/components/command-palette/palette-store.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatShortcut } from '#lib/shortcuts.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { DOCS_URL, SUPPORT_URL } from '../support.ts';
	import FeedbackButton from './feedback-button.svelte';
	import { frameTrail } from './navigation.ts';
	import { pageTitle } from './page-title.svelte.ts';

	const sidebar = Sidebar.useSidebar();
	// A client who only approves has no commands to search.
	const searchable = $derived(!isConfinedApprover(workspaceCtx.currentWorkspace));
	const trail = $derived(frameTrail(page.url.pathname, pageTitle.current));
</script>

<div
	class="hidden h-14 shrink-0 items-center gap-2 border-b bg-background px-3 md:flex"
	data-testid="top-bar"
>
	<button
		type="button"
		class="grid size-8 shrink-0 place-items-center rounded-[4px] text-muted-foreground hover:bg-navigation-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		aria-label={m.common_toggle_sidebar()}
		aria-expanded={sidebar.open}
		title={m.common_toggle_sidebar()}
		data-testid="sidebar-collapse"
		onclick={() => sidebar.toggle()}
	>
		<PanelLeft class="size-4 rtl:-scale-x-100" aria-hidden="true" />
	</button>
	<!-- The page's own heading says the same to a screen reader. -->
	<p
		class="flex min-w-0 flex-1 items-center gap-1.5 text-sm font-medium"
		aria-hidden="true"
		data-testid="top-bar-trail"
	>
		{#each trail as part, index (index)}
			{#if index > 0}<span class="text-muted-foreground">/</span>{/if}
			<span class={['truncate', index < trail.length - 1 && 'shrink-0 text-muted-foreground']}
				>{part}</span
			>
		{/each}
	</p>
	<div class="flex shrink-0 items-center gap-1.5">
		{#if searchable}
			<button
				type="button"
				class="flex h-8 w-56 items-center gap-2 border bg-card px-2.5 text-sm text-muted-foreground hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none max-lg:w-40"
				aria-haspopup="dialog"
				data-testid="top-bar-search"
				onclick={() => commandPalette.open()}
			>
				<Search class="size-4 shrink-0" aria-hidden="true" />
				<span class="min-w-0 flex-1 truncate text-start">{m.common_search()}</span>
				<kbd class="font-sans text-xs">{formatShortcut('mod+k')}</kbd>
			</button>
		{/if}
		<FeedbackButton />
		<Button variant="outline" href={DOCS_URL} target="_blank" rel="noopener">
			<BookOpen aria-hidden="true" />{m.postmovo_nav_docs()}
		</Button>
		<Button variant="outline" href={SUPPORT_URL}>
			<MessageCircle aria-hidden="true" />{m.preview_support()}
		</Button>
	</div>
</div>
