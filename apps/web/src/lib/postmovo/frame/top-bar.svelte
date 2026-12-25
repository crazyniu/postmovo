<script lang="ts">
	// PostMovo fork: the bar over every page from tablet width up: the sidebar's
	// switch, where you are, the search box, and Feedback, Docs and Support.
	import { BookOpen, MessageCircle, PanelLeft, Search } from '@lucide/svelte';
	import { page } from '$app/state';
	import { Badge } from '@openpost/ui/components/badge';
	import * as Breadcrumb from '@openpost/ui/components/breadcrumb';
	import { Button } from '@openpost/ui/components/button';
	import { Kbd } from '@openpost/ui/components/kbd';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { commandPalette } from '#lib/components/command-palette/palette-store.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatShortcut } from '#lib/shortcuts.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { DOCS_URL, SUPPORT_URL } from '../support.ts';
	import FeedbackButton from './feedback-button.svelte';
	import { frameSection, frameTitle } from './navigation.ts';
	import { pageTitle } from './page-title.svelte.ts';

	const sidebar = Sidebar.useSidebar();
	// A client who only approves has no commands to search.
	const searchable = $derived(!isConfinedApprover(workspaceCtx.currentWorkspace));
	const title = $derived(frameTitle(page.url.pathname, pageTitle.current));
	const section = $derived(frameSection(page.url.pathname));
</script>

<div
	class="hidden h-14 shrink-0 items-center gap-2 border-b bg-background px-3 md:flex"
	data-testid="top-bar"
>
	<Button
		variant="ghost"
		size="icon"
		aria-label={m.common_toggle_sidebar()}
		aria-expanded={sidebar.open}
		title={m.common_toggle_sidebar()}
		data-testid="sidebar-collapse"
		onclick={() => sidebar.toggle()}
	>
		<PanelLeft class="rtl:-scale-x-100" aria-hidden="true" />
	</Button>
	<!-- The page's own heading says the same to a screen reader. -->
	<Breadcrumb.Root class="min-w-0 flex-1" aria-hidden="true" data-testid="top-bar-title">
		<Breadcrumb.List class="flex-nowrap">
			{#if section}
				<Breadcrumb.Item class="shrink-0">{section.label()}</Breadcrumb.Item>
				<Breadcrumb.Separator />
			{/if}
			<Breadcrumb.Item class="min-w-0">
				<Breadcrumb.Page class="truncate">{title}</Breadcrumb.Page>
				{#if pageTitle.count !== undefined}
					<Badge variant="secondary" data-testid="top-bar-count">{pageTitle.count}</Badge>
				{/if}
			</Breadcrumb.Item>
		</Breadcrumb.List>
	</Breadcrumb.Root>
	<div class="flex shrink-0 items-center gap-1.5">
		{#if searchable}
			<Button
				variant="outline"
				class="w-56 justify-start pe-1.5 font-normal text-muted-foreground max-lg:w-40"
				aria-haspopup="dialog"
				data-testid="top-bar-search"
				onclick={() => commandPalette.open()}
			>
				<Search aria-hidden="true" />
				<span class="min-w-0 flex-1 truncate text-start">{m.common_search()}</span>
				<Kbd>{formatShortcut('mod+k')}</Kbd>
			</Button>
		{/if}
		<FeedbackButton />
		<Button variant="outline" href={DOCS_URL} target="_blank" rel="noopener">
			<BookOpen aria-hidden="true" />{m.postmovo_nav_docs()}
		</Button>
		<Button variant="outline" href={SUPPORT_URL}>
			<MessageCircle aria-hidden="true" />{m.postmovo_nav_support()}
		</Button>
	</div>
</div>
