<script lang="ts">
	// PostMovo fork: from md up the Settings menu replaces the app sidebar, as
	// in Buffer (postmovo/settings-sidebar-nav.svelte). Phones get the same
	// menu as the first Settings page; each entry opens its own page.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getSettingsDestinations,
		settingsDestinationIcons,
		type SettingsAccess
	} from '#lib/settings-navigation.ts';
	import { settingsRailGroups } from '#lib/postmovo/settings-groups.ts';

	let { access }: { access: SettingsAccess } = $props();

	const groups = $derived(settingsRailGroups(getSettingsDestinations(access)));
</script>

<nav
	class="flex flex-col gap-6"
	aria-label={m.settings_groups_label()}
	data-testid="settings-navigation"
>
	{#each groups as group (group.id)}
		<section class="flex flex-col gap-2" aria-labelledby={`settings-group-${group.id}`}>
			<h2 id={`settings-group-${group.id}`} class="text-sm font-medium text-muted-foreground">
				{group.label}
			</h2>
			<ul class="divide-y overflow-hidden rounded-xl border bg-card">
				{#each group.entries as entry (entry.id)}
					<li>
						<a
							href={resolveAppPath(`/settings?tab=${entry.id}`)}
							class="flex min-h-12 items-center gap-3 px-4 text-sm hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
							data-settings-tab={entry.id}
						>
							<ThemeIcon
								role={settingsDestinationIcons[entry.id]}
								class="size-4 shrink-0 text-muted-foreground"
							/>
							<span class="min-w-0 flex-1 truncate">{entry.label}</span>
							<ThemeIcon role="chevron-right" class="size-4 shrink-0 text-muted-foreground" />
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</nav>
