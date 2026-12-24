<script lang="ts" generics="P extends { platform: string }">
	// PostMovo's connect dialog: one tile per network with the kinds of account
	// it takes. Choosing a tile goes straight to that network's sign-in.
	import { networkAccountKinds } from './connect-grid.ts';
	import PlatformTile from '../platform-tile.svelte';

	let {
		providers,
		title,
		enabled,
		note,
		onselect,
		wide = false
	}: {
		providers: readonly P[];
		title: (provider: P) => string;
		enabled: (provider: P) => boolean;
		/** Why the network can't connect right now, shown instead of its account kinds. */
		note: (provider: P) => string;
		onselect: (provider: P) => void;
		/** In a page, the columns follow the room there is; it sits in a `@container`. */
		wide?: boolean;
	} = $props();
</script>

<ul
	class={[
		'grid auto-rows-fr grid-cols-2 gap-3',
		wide ? '@md:grid-cols-3 @3xl:grid-cols-4' : 'sm:grid-cols-3'
	]}
	data-testid="provider-list"
>
	{#each providers as provider (provider.platform)}
		{@const detail = note(provider) || networkAccountKinds(provider.platform)}
		<li>
			<button
				type="button"
				data-testid={`provider-card-${provider.platform}`}
				class="flex h-full min-h-16 w-full items-center gap-3 rounded-xl border bg-card p-3 text-start transition-colors hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:border-border disabled:hover:bg-card"
				disabled={!enabled(provider)}
				onclick={() => onselect(provider)}
			>
				<PlatformTile platform={provider.platform} glyph={20} class="size-10 shrink-0 rounded-lg" />
				<span class="grid min-w-0 gap-0.5">
					<span class="truncate text-sm font-semibold">{title(provider)}</span>
					{#if detail}
						<span class="text-xs leading-4 text-muted-foreground">{detail}</span>
					{/if}
				</span>
			</button>
		</li>
	{/each}
</ul>
