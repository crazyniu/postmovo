<script lang="ts">
	// PostMovo fork: Buffer's phone bar. Home, the main areas plus More; New sits
	// in the top bar.
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import {
		isConfinedApprover,
		isMoreNavigationRoute,
		isNavigationItemActive,
		isNavigationItemAvailable,
		primaryNavigation,
		type PrimaryNavigationItem
	} from '#lib/app-navigation.ts';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';
	import { postmovoNavigationPath } from '#lib/postmovo/shell.ts';
	import { m } from '#lib/paraglide/messages.js';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import MobileMoreMenu from './mobile-more-menu.svelte';

	const areas: { id: PrimaryNavigationItem['id']; icon: ThemeIconRole; label: () => string }[] = [
		{ id: 'publications', icon: 'calendar', label: () => m.postmovo_nav_publish() },
		{ id: 'communications', icon: 'communications', label: () => m.postmovo_nav_community() },
		{ id: 'analytics', icon: 'analytics', label: () => m.postmovo_nav_insights() }
	];
	const items = $derived(
		areas
			.map((area) => ({ ...area, item: primaryNavigation.find((item) => item.id === area.id)! }))
			.filter(({ item }) => isNavigationItemAvailable(item, workspaceCtx.currentWorkspace))
	);
	const pathname = $derived(String(page.url.pathname));
	const showHome = $derived(!isConfinedApprover(workspaceCtx.currentWorkspace));
	const homeActive = $derived(pathname === '/home');
	// More holds everything the bar doesn't show, so it is active only off the bar.
	const moreActive = $derived(
		!homeActive &&
			!items.some(({ item }) => isNavigationItemActive(item, pathname)) &&
			isMoreNavigationRoute(pathname)
	);

	let moreMenuOpen = $state(false);
	let moreMenuContent = $state<HTMLDivElement | null>(null);

	function focusMoreMenuOnOpen(event: Event) {
		if (!moreMenuContent) return;
		event.preventDefault();
		if (!moreMenuContent.contains(moreMenuContent.ownerDocument.activeElement)) {
			moreMenuContent.focus({ preventScroll: true });
		}
	}

	const tabClass =
		'flex min-h-[var(--theme-touch-target)] w-full flex-col items-center justify-center gap-1 rounded-md px-1 transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none';
</script>

<nav
	data-slot="mobile-bottom-nav"
	class="fixed inset-x-0 bottom-0 z-30 border-t bg-background/96 px-2 pt-1 pb-[max(0.35rem,env(safe-area-inset-bottom))] backdrop-blur-md md:hidden"
	aria-label={m.sidebar_primary_navigation()}
>
	<ul
		class="grid min-h-[calc(var(--mobile-bottom-nav-height)-0.6rem)]"
		style="grid-template-columns: repeat({items.length + (showHome ? 2 : 1)}, minmax(0, 1fr));"
	>
		{#if showHome}
			<li>
				<a
					href={resolveAppPath('/home')}
					data-theme-navigation-item
					data-active={homeActive}
					class={[tabClass, homeActive ? 'text-primary' : 'text-muted-foreground']}
					aria-current={homeActive ? 'page' : undefined}
				>
					<ThemeIcon role="home" class="size-5" />
					<span class="max-w-full truncate text-[0.6875rem] leading-none font-medium"
						>{m.preview_home()}</span
					>
				</a>
			</li>
		{/if}
		{#each items as { id, icon, label, item } (id)}
			{@const active = isNavigationItemActive(item, pathname)}
			<li>
				<a
					href={resolveAppPath(postmovoNavigationPath(id, item.href, publicationView.href))}
					data-theme-navigation-item
					data-active={active}
					class={[tabClass, active ? 'text-primary' : 'text-muted-foreground']}
					aria-current={active ? 'page' : undefined}
				>
					<ThemeIcon role={icon} class="size-5" />
					<span class="max-w-full truncate text-[0.6875rem] leading-none font-medium"
						>{label()}</span
					>
				</a>
			</li>
		{/each}
		<li>
			<DropdownMenu.Root bind:open={moreMenuOpen}>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<button
							{...props}
							type="button"
							data-theme-navigation-item
							data-active={moreActive}
							class={[tabClass, moreActive ? 'text-primary' : 'text-muted-foreground']}
							aria-current={moreActive ? 'page' : undefined}
						>
							<ThemeIcon role="menu" class="size-5" />
							<span class="max-w-full truncate text-[0.6875rem] leading-none font-medium"
								>{m.sidebar_more()}</span
							>
						</button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.SheetContent
					bind:ref={moreMenuContent}
					onOpenAutoFocus={focusMoreMenuOnOpen}
					onCloseAutoFocus={(event) => {
						if (moreMenuOpen) event.preventDefault();
					}}
				>
					<MobileMoreMenu onNavigate={() => (moreMenuOpen = false)} />
				</DropdownMenu.SheetContent>
			</DropdownMenu.Root>
		</li>
	</ul>
</nav>
