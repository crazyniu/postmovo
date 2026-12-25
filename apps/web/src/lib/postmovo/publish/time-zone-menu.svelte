<script lang="ts">
	// PostMovo fork: Buffer's time zone menu on Publish. It changes the zone
	// the queue and calendar are shown in on this device; the workspace's own
	// zone heads the list and is what posting schedules use.
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import TimezoneList from '#lib/components/timezone-list.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getTimezoneLabel } from '#lib/settings/settings-data.ts';
	import { zoneCity } from './time-zone.ts';

	let {
		value,
		workspaceZone,
		onchange
	}: { value: string; workspaceZone: string; onchange: (zone: string) => void } = $props();

	let open = $state(false);
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="ghost"
				aria-label={m.postmovo_publish_time_zone({ zone: zoneCity(value) })}
				title={m.postmovo_publish_time_zone({ zone: getTimezoneLabel(value, getLocaleTag()) })}
				data-testid="publish-time-zone"
			>
				<ThemeIcon role="time" class="size-4" />{zoneCity(value)}
				<ThemeIcon role="chevron-down" class="size-4 opacity-50" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="end" class="w-72 p-0">
		<TimezoneList
			{value}
			lead={{ value: workspaceZone, heading: m.postmovo_publish_workspace_zone() }}
			onpick={(zone) => {
				open = false;
				onchange(zone);
			}}
		/>
	</Popover.Content>
</Popover.Root>
