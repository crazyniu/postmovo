<script lang="ts">
	// A box on Home: a picture where it has one, its name, and what to do.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	let {
		icon,
		name,
		picture,
		pictureActs = false,
		action,
		children,
		testId
	}: {
		icon: ThemeIconRole;
		name: string;
		picture?: Snippet;
		/** Parts of the picture can be clicked, so everyone gets to know of it. */
		pictureActs?: boolean;
		/** Beside the name. */
		action?: Snippet;
		children: Snippet;
		testId: string;
	} = $props();
</script>

<Card.Root role="region" data-slot="home-card" aria-label={name} data-testid={testId}>
	{#if picture}
		<div data-slot="picture" dir="ltr" aria-hidden={pictureActs ? undefined : 'true'}>
			{@render picture()}
		</div>
	{/if}
	<div data-slot="home-card-body">
		<div data-slot="home-card-head">
			<span data-slot="name-tag"><ThemeIcon role={icon} class="size-3.5" />{name}</span>
			{@render action?.()}
		</div>
		{@render children()}
	</div>
</Card.Root>
