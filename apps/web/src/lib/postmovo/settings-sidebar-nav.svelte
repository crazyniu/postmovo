<script lang="ts">
	// PostMovo fork: the Settings menu, which takes the place of the main one in
	// the sidebar. Its first row returns to the page Settings was opened from.
	import { ChevronLeft } from '@lucide/svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getSettingsDestinations,
		normalizeSettingsTab,
		settingsDestinationIcons
	} from '#lib/settings-navigation.ts';
	import { createSettingsAccess } from './settings-access.svelte.ts';
	import { settingsRailGroups } from './settings-groups.ts';

	let { backHref, onNavigate }: { backHref: string; onNavigate?: () => void } = $props();

	const access = createSettingsAccess();
	const groups = $derived(settingsRailGroups(getSettingsDestinations(access.current)));
	const active = $derived(
		normalizeSettingsTab(
			page.url.searchParams.get('tab') || page.url.hash.replace(/^#/, '') || null,
			access.current
		)
	);
</script>

<Sidebar.Menu data-testid="settings-sidebar-nav">
	<Sidebar.MenuItem>
		<Sidebar.MenuButton
			class="h-11 pt-3 font-medium text-muted-foreground group-data-[collapsible=icon]:pt-2!"
			tooltipContent={m.common_back()}
			onclick={() => {
				onNavigate?.();
				void goto(resolveAppPath(backHref));
			}}
			aria-label={m.common_back()}
			data-testid="settings-back"
		>
			<ChevronLeft class="rtl:-scale-x-100" aria-hidden="true" />
			<span>{m.common_settings()}</span>
		</Sidebar.MenuButton>
	</Sidebar.MenuItem>
</Sidebar.Menu>
<nav aria-label={m.settings_groups_label()} class="contents">
	{#each groups as group, index (group.id)}
		<Sidebar.Group class={['p-0', index > 0 && 'mt-3']}>
			<Sidebar.GroupLabel
				class="font-medium text-muted-foreground group-data-[collapsible=icon]:hidden"
				>{group.label}</Sidebar.GroupLabel
			>
			<Sidebar.Menu class="gap-0.5">
				{#each group.entries as entry (entry.id)}
					<Sidebar.MenuItem>
						<Sidebar.MenuButton
							isActive={active === entry.id}
							class="text-sm [@media(pointer:coarse)]:h-11"
							tooltipContent={entry.label}
							data-settings-tab={entry.id}
						>
							{#snippet child({ props })}
								<a
									{...props}
									href={resolveAppPath(entry.href)}
									aria-current={active === entry.id ? 'page' : undefined}
									onclick={() => onNavigate?.()}
								>
									<ThemeIcon role={settingsDestinationIcons[entry.id]} class="size-4 shrink-0" />
									<span class="truncate">{entry.label}</span>
								</a>
							{/snippet}
						</Sidebar.MenuButton>
					</Sidebar.MenuItem>
				{/each}
			</Sidebar.Menu>
		</Sidebar.Group>
	{/each}
</nav>
