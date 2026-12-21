<script lang="ts">
	// PostMovo fork: Buffer's time zone menu on Publish. It changes the zone
	// the queue and calendar are shown in on this device; the workspace's own
	// zone heads the list and is what posting schedules use.
	import * as Select from '@openpost/ui/components/select';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getTimezoneLabel,
		timezoneOptions,
		type TimezoneOption
	} from '#lib/settings/settings-data.ts';
	import { zoneCity } from './time-zone.ts';

	let {
		value,
		workspaceZone,
		onchange
	}: { value: string; workspaceZone: string; onchange: (zone: string) => void } = $props();

	const locale = getLocaleTag();
	const groups = $derived.by(() => {
		const byRegion = new Map<string, TimezoneOption[]>();
		for (const option of timezoneOptions(value, locale)) {
			if (option.value === workspaceZone) continue;
			byRegion.set(option.group, [...(byRegion.get(option.group) ?? []), option]);
		}
		return [...byRegion];
	});
</script>

<Select.Root type="single" {value} onValueChange={onchange}>
	<Select.Trigger
		class="h-8 w-auto gap-1.5 border-0 bg-transparent px-1.5 text-sm font-medium shadow-none hover:bg-muted [@media(pointer:coarse)]:h-11"
		aria-label={m.postmovo_publish_time_zone({ zone: zoneCity(value) })}
		title={m.postmovo_publish_time_zone({ zone: getTimezoneLabel(value, locale) })}
		data-testid="publish-time-zone"
	>
		<ThemeIcon role="time" class="size-4" />{zoneCity(value)}
	</Select.Trigger>
	<Select.Content class="max-h-80 overflow-y-auto" align="end">
		<Select.Group>
			<Select.GroupHeading class="text-xs"
				>{m.postmovo_publish_workspace_zone()}</Select.GroupHeading
			>
			<Select.Item value={workspaceZone}>{getTimezoneLabel(workspaceZone, locale)}</Select.Item>
		</Select.Group>
		{#each groups as [region, options] (region)}
			<Select.Group>
				<Select.GroupHeading class="text-xs">{region}</Select.GroupHeading>
				{#each options as option (option.value)}
					<Select.Item value={option.value}>{option.label}</Select.Item>
				{/each}
			</Select.Group>
		{/each}
	</Select.Content>
</Select.Root>
