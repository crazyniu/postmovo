<script lang="ts">
	// Every time zone, found by its city, its region or its distance to GMT.
	import * as Command from '@openpost/ui/components/command';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getTimezoneLabel,
		timezoneOptions,
		type TimezoneOption
	} from '#lib/settings/settings-data.ts';

	let {
		value,
		lead,
		onpick
	}: {
		value: string;
		/** A zone that stands above the others, under a heading of its own. */
		lead?: { value: string; heading: string };
		onpick: (value: string) => void;
	} = $props();

	const locale = getLocaleTag();
	const regions = $derived.by(() => {
		const byRegion = new Map<string, TimezoneOption[]>();
		for (const option of timezoneOptions(value, locale)) {
			if (option.value === lead?.value) continue;
			byRegion.set(option.group, [...(byRegion.get(option.group) ?? []), option]);
		}
		return [...byRegion];
	});
</script>

{#snippet zone(option: { value: string; label: string })}
	<Command.Item
		value="{option.label} {option.value.replaceAll('_', ' ')}"
		data-checked={option.value === value}
		onSelect={() => onpick(option.value)}><span class="truncate">{option.label}</span></Command.Item
	>
{/snippet}

<Command.Root>
	<Command.Input
		placeholder={m.postmovo_time_zone_search()}
		aria-label={m.postmovo_time_zone_search()}
	/>
	<Command.List>
		<Command.Empty>{m.stock_media_empty()}</Command.Empty>
		{#if lead}
			<Command.Group heading={lead.heading}>
				{@render zone({ value: lead.value, label: getTimezoneLabel(lead.value, locale) })}
			</Command.Group>
		{/if}
		{#each regions as [region, options] (region)}
			<Command.Group heading={region}>
				{#each options as option (option.value)}{@render zone(option)}{/each}
			</Command.Group>
		{/each}
	</Command.List>
</Command.Root>
