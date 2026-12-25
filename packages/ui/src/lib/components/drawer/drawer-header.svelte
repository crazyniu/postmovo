<script lang="ts">
	// The drawer's name with its close button; details add a picture, a state,
	// a line about it and what can be done with it.
	import { Dialog as SheetPrimitive } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { ThemeIcon } from '../../themes/icons/index.js';
	import { getUiMessages } from '../../messages.js';
	import { Button } from '../button/index.js';
	import SheetTitle from '../sheet/sheet-title.svelte';
	import SheetDescription from '../sheet/sheet-description.svelte';

	const m = getUiMessages();

	let {
		title,
		description = '',
		picture,
		badge,
		actions,
		tools
	}: {
		title: string;
		description?: string;
		picture?: Snippet;
		badge?: Snippet;
		actions?: Snippet;
		/** Beside the close button. */
		tools?: Snippet;
	} = $props();
</script>

{#snippet heading()}
	<div class="flex min-h-(--theme-control-height) min-w-0 flex-wrap items-center gap-2">
		<SheetTitle class="min-w-0 break-words">{title}</SheetTitle>
		{@render badge?.()}
	</div>
{/snippet}

<div data-slot="drawer-header">
	<div class="flex min-w-0 items-start gap-2">
		<div class="min-w-0 flex-1">
			{#if picture}{@render picture()}{:else}{@render heading()}{/if}
		</div>
		{#if tools}
			<div class="flex h-(--theme-control-height) shrink-0 items-center gap-2">
				{@render tools()}
			</div>
		{/if}
		<SheetPrimitive.Close data-slot="sheet-close">
			{#snippet child({ props })}
				<Button {...props} variant="outline" size="icon" aria-label={m.common_close()}>
					<ThemeIcon role="close" />
				</Button>
			{/snippet}
		</SheetPrimitive.Close>
	</div>
	{#if picture}{@render heading()}{/if}
	{#if description}
		<SheetDescription class="text-sm">{description}</SheetDescription>
	{/if}
	{#if actions}
		<div class="flex flex-wrap items-center gap-2">{@render actions()}</div>
	{/if}
</div>
