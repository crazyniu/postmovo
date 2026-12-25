<script lang="ts">
	// One setting that is on or off, with a line about it. What it opens stands below.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { Switch } from '@openpost/ui/components/switch';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		label,
		description = '',
		icon,
		checked,
		disabled = false,
		onchange,
		children,
		testId
	}: {
		label: string;
		description?: string;
		icon?: ThemeIconRole;
		checked: boolean;
		disabled?: boolean;
		onchange: (checked: boolean) => void;
		/** Shown while the setting is on. */
		children?: Snippet;
		testId?: string;
	} = $props();

	const id = $props.id();
</script>

<Card.Root data-slot="switch-row" data-testid={testId}>
	<div data-slot="switch-row-head">
		{#if icon}<ThemeIcon role={icon} class="size-4 shrink-0 text-muted-foreground" />{/if}
		<label for={id} class="min-w-0 flex-1 cursor-pointer">
			<span class="block truncate">{label}</span>
			{#if description}
				<span id="{id}-about" class="block text-xs text-muted-foreground">{description}</span>
			{/if}
		</label>
		<Switch
			{id}
			{checked}
			{disabled}
			aria-describedby={description ? `${id}-about` : undefined}
			onCheckedChange={onchange}
		/>
	</div>
	{#if checked && children}
		<div data-slot="switch-row-body">{@render children()}</div>
	{/if}
</Card.Root>
