<script lang="ts" generics="P extends { platform: string }">
	// PostMovo's connect dialog: one tile per network with the kinds of account
	// it takes. Choosing a tile goes straight to that network's sign-in.
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { getPlatformColor } from '#lib/utils.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { networkAccountKinds } from './connect-grid.ts';
	import youtube from '../../../../../../assets/logos/youtube.svg?raw';

	// YouTube's brand rules ask for its own full-colour mark, never a recoloured one.
	const youtubeMark = youtube.replace('<svg ', '<svg aria-hidden="true" class="w-8 h-auto" ');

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

<ul class="grid grid-cols-2 gap-2 sm:grid-cols-3" data-testid="provider-list">
	{#each providers as provider (key(provider))}
		{@const busy = connecting(provider)}
		{@const detail = busy
			? m.common_connecting()
			: note(provider) || networkAccountKinds(provider.platform)}
		<li>
			<button
				type="button"
				data-testid={`provider-card-${testId(provider)}`}
				class="flex h-full min-h-28 w-full flex-col items-start gap-2 rounded-xl border bg-card p-3 text-start transition-colors hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:border-border disabled:hover:bg-card"
				disabled={!enabled(provider)}
				aria-busy={busy}
				onclick={() => onselect(provider)}
			>
				<span
					class={`flex size-10 items-center justify-center rounded-[10px] ${provider.platform === 'youtube' && !busy ? 'border bg-white' : getPlatformColor(provider.platform)}`}
				>
					{#if provider.platform === 'youtube' && !busy}
						<!-- eslint-disable-next-line svelte/no-at-html-tags -->
						{@html youtubeMark}
					{:else if busy}
						<ProtectedIcon
							icon="loading"
							class="size-5 animate-spin text-white motion-reduce:animate-none"
						/>
					{:else}
						<PlatformIcon platform={provider.platform} class="size-5 text-white" />
					{/if}
				</span>
				<span class="grid min-w-0 gap-0.5">
					<span class="truncate text-sm font-medium">{title(provider)}</span>
					{#if detail}
						<span class="text-xs leading-4 text-muted-foreground">{detail}</span>
					{/if}
				</span>
			</button>
		</li>
	{/each}
</ul>
