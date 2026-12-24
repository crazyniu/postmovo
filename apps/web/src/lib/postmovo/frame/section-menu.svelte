<script lang="ts">
	// The pages of a section, in the main menu's place. The first row brings the
	// main menu back without leaving the page.
	import { ChevronLeft } from '@lucide/svelte';
	import { page } from '$app/state';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { isBrowserHandledClick } from '#lib/app-navigation.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { framePageOf, type FrameEntry, type FramePage } from './navigation.ts';

	let {
		entry,
		pages,
		hrefOf = (item) => item.href,
		onback,
		onnavigate
	}: {
		entry: FrameEntry;
		pages: readonly FramePage[];
		/** A page may open where it was last left, such as the Posts page on its calendar. */
		hrefOf?: (item: FramePage) => string;
		onback: () => void;
		onnavigate: () => void;
	} = $props();

	const active = $derived(framePageOf(entry, page.url.pathname)?.id);
</script>

<Sidebar.Menu class="gap-0.5" data-testid="sidebar-section">
	<Sidebar.MenuItem>
		<Sidebar.MenuButton
			class="font-medium text-muted-foreground"
			tooltipContent={m.common_back()}
			onclick={onback}
			data-testid="sidebar-section-back"
		>
			<ChevronLeft class="rtl:-scale-x-100" aria-hidden="true" />
			<span>{entry.label()}</span>
		</Sidebar.MenuButton>
	</Sidebar.MenuItem>
	{#each pages as item (item.id)}
		<Sidebar.MenuItem>
			<Sidebar.MenuButton
				isActive={active === item.id}
				class="text-sm"
				tooltipContent={item.label()}
				onclick={(event) => {
					if (!isBrowserHandledClick(event)) onnavigate();
				}}
			>
				{#snippet child({ props })}
					<a
						{...props}
						href={resolveAppPath(hrefOf(item))}
						aria-current={active === item.id ? 'page' : undefined}
					>
						<item.icon aria-hidden="true" />
						<span>{item.label()}</span>
					</a>
				{/snippet}
			</Sidebar.MenuButton>
		</Sidebar.MenuItem>
	{/each}
</Sidebar.Menu>
