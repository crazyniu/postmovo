<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
	import * as Select from '@openpost/ui/components/select';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getSettingsDestinations,
		type SettingsAccess,
		type SettingsDestinationID
	} from '#lib/settings-navigation.ts';
	import { settingsRailGroups } from '#lib/postmovo/settings-groups.ts';

	// PostMovo fork: from md up the Settings menu replaces the app sidebar, as
	// in Buffer (postmovo/settings-sidebar-nav.svelte). Phones pick a
	// destination here.
	interface Props {
		active: SettingsDestinationID;
		access: SettingsAccess;
	}

	let { active, access }: Props = $props();

	const allDestinations = $derived(getSettingsDestinations(access));
	const activeDestination = $derived(
		allDestinations.find((destination) => destination.id === active) ?? allDestinations[0]
	);
	const activeLabel = $derived(activeDestination?.label ?? m.common_general());
	const visibleGroups = $derived(settingsRailGroups(allDestinations));

	function openDestination(destination: string) {
		void goto(resolveAppPath(`/settings?tab=${destination}`));
	}
</script>

<div class="min-w-0 md:hidden" data-testid="settings-navigation">
	<Select.Root
		type="single"
		value={active}
		onValueChange={(value) => value && openDestination(value)}
	>
		<Select.Trigger class="min-h-11 w-full" aria-label={m.common_settings()}>
			{activeLabel}
		</Select.Trigger>
		<Select.Content>
			{#each visibleGroups as group, index (group.id)}
				{#if index > 0}<Select.Separator />{/if}
				<Select.Group>
					<Select.GroupHeading>{group.label}</Select.GroupHeading>
					{#each group.entries as entry (entry.id)}
						<Select.Item value={entry.id}>{entry.label}</Select.Item>
					{/each}
				</Select.Group>
			{/each}
		</Select.Content>
	</Select.Root>
</div>
