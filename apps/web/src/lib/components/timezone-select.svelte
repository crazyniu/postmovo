<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { getTimezoneLabel } from '#lib/settings/settings-data.ts';
	import { cn } from '#lib/utils.ts';
	import TimezoneList from './timezone-list.svelte';

	let {
		id,
		value = $bindable('UTC'),
		disabled = false,
		triggerClass = 'w-full',
		onchange
	}: {
		id: string;
		value?: string;
		disabled?: boolean;
		triggerClass?: string;
		onchange?: (value: string) => void;
	} = $props();

	let open = $state(false);
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				{id}
				variant="outline"
				{disabled}
				class={cn('justify-between px-3 font-normal', triggerClass)}
			>
				<!-- A long zone name shortens instead of pushing the arrow out of the field. -->
				<span class="min-w-0 truncate">{getTimezoneLabel(value, getLocaleTag())}</span>
				<ThemeIcon role="chevron-down" class="size-4 shrink-0 opacity-50" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" class="w-(--bits-popover-anchor-width) min-w-64 p-0">
		<TimezoneList
			{value}
			onpick={(next) => {
				open = false;
				if (next === value) return;
				value = next;
				onchange?.(next);
			}}
		/>
	</Popover.Content>
</Popover.Root>
