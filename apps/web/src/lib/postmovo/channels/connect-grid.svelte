<script lang="ts" generics="P extends { platform: string }">
	// PostMovo's connect dialog: one tile per network with the kinds of account
	// it takes. Choosing a tile goes straight to that network's sign-in.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { networkAccountKinds } from './connect-grid.ts';
	import PlatformTile from '../platform-tile.svelte';

	let {
		providers,
		key,
		testId,
		title,
		enabled,
		connecting,
		note,
		onselect
	}: {
		providers: readonly P[];
		key: (provider: P) => string;
		testId: (provider: P) => string;
		title: (provider: P) => string;
		enabled: (provider: P) => boolean;
		connecting: (provider: P) => boolean;
		/** Why the network can't connect right now, shown instead of its account kinds. */
		note: (provider: P) => string;
		onselect: (provider: P) => void;
	} = $props();
</script>

<ul class="grid grid-cols-2 gap-3 sm:grid-cols-3" data-testid="provider-list">
	{#each providers as provider (key(provider))}
		{@const busy = connecting(provider)}
		{@const detail = busy
			? m.common_connecting()
			: note(provider) || networkAccountKinds(provider.platform)}
		<li>
			<button
				type="button"
				data-testid={`provider-card-${testId(provider)}`}
				class="flex h-full min-h-36 w-full flex-col items-center justify-center gap-3 rounded-xl border bg-card px-3 py-5 text-center transition-colors hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:border-border disabled:hover:bg-card"
				disabled={!enabled(provider)}
				aria-busy={busy}
				onclick={() => onselect(provider)}
			>
				{#if busy}
					<span class="flex size-12 items-center justify-center rounded-xl bg-muted">
						<ProtectedIcon
							icon="loading"
							class="size-5 animate-spin text-muted-foreground motion-reduce:animate-none"
						/>
					</span>
				{:else}
					<PlatformTile platform={provider.platform} glyph={24} class="size-12 rounded-xl" />
				{/if}
				<span class="grid min-w-0 justify-items-center gap-0.5">
					<span class="truncate text-base font-semibold">{title(provider)}</span>
					{#if detail}
						<span class="text-sm leading-5 text-muted-foreground">{detail}</span>
					{/if}
				</span>
			</button>
		</li>
	{/each}
</ul>
