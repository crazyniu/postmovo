<script lang="ts" generics="P extends { platform: string }">
	// The networks to connect, in the New connection drawer and below the
	// connected channels: found by name or by what they are for, one line each.
	// Choosing one goes straight to its sign-in.
	import { buttonVariants } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import ListSearch from '#lib/components/list-search.svelte';
	import { commaList, dotted } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { popularFirst } from '../channel-networks.ts';
	import { networkType, networkTypeLabel, networkTypes } from '../connections/network-types.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import { networkAccountKinds } from './connect-grid.ts';

	let {
		providers,
		title,
		enabled,
		note,
		factsOf,
		onselect
	}: {
		providers: readonly P[];
		title: (provider: P) => string;
		enabled: (provider: P) => boolean;
		/** Why the network can't connect right now, shown instead of its account kinds. */
		note: (provider: P) => string;
		/** How many of its channels are connected, and what can be posted there. */
		factsOf?: (platform: string) => { connected: number; posts: readonly string[] };
		onselect: (provider: P) => void;
	} = $props();

	let search = $state('');
	let type = $state('');
	const typeOptions = $derived([
		{ value: '', label: m.media_all_types() },
		...networkTypes.map((id) => ({ value: id, label: networkTypeLabel(id) }))
	]);
	const shown = $derived.by(() => {
		const wanted = search.trim().toLocaleLowerCase();
		// Networks that can't be connected yet close the list.
		const ordered = popularFirst(providers);
		return [
			...ordered.filter((provider) => enabled(provider)),
			...ordered.filter((provider) => !enabled(provider))
		].filter(
			(provider) =>
				(!type || networkType(provider.platform) === type) &&
				(!wanted || title(provider).toLocaleLowerCase().includes(wanted))
		);
	});
</script>

<div data-slot="page-stack">
	<Toolbar.Root>
		<Toolbar.Fill>
			<ListSearch
				label={m.postmovo_connections_search_networks()}
				clearLabel={m.posts_clear_search()}
				bind:value={search}
				onclear={() => (search = '')}
			/>
		</Toolbar.Fill>
		<PickMenu
			icon="layout"
			label={m.media_type()}
			value={type}
			options={typeOptions}
			onpick={(next) => (type = next)}
		/>
	</Toolbar.Root>
	{#if shown.length}
		<ul data-slot="choice-list" data-plain data-testid="provider-list">
			{#each shown as provider (provider.platform)}
				{@const open = enabled(provider)}
				{@const facts = factsOf?.(provider.platform)}
				<li>
					<button
						type="button"
						data-slot="choice"
						data-testid={`provider-card-${provider.platform}`}
						disabled={!open}
						onclick={() => onselect(provider)}
					>
						<PlatformTile
							platform={provider.platform}
							glyph={12}
							class="size-5 shrink-0 rounded-[4px]"
						/>
						<bdi class="shrink-0">{title(provider)}</bdi>
						<span class="min-w-0 flex-1 truncate text-muted-foreground"
							>{open
								? dotted([networkAccountKinds(provider.platform), facts && commaList(facts.posts)])
								: ''}</span
						>
						{#if facts?.connected}
							<span class="shrink-0 text-muted-foreground tabular-nums"
								>{m.postmovo_home_channels_count({ count: facts.connected })}</span
							>
						{/if}
						{#if open}
							<span class={buttonVariants({ variant: 'ghost', size: 'sm' })}>
								<ThemeIcon role="add" class="size-4" />{m.common_connect()}
							</span>
						{:else}
							<span class="text-end">{note(provider)}</span>
						{/if}
					</button>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="text-muted-foreground">{m.postmovo_connections_no_network()}</p>
	{/if}
</div>
