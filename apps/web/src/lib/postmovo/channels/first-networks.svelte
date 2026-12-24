<script lang="ts" generics="P extends { platform: string }">
	// PostMovo fork: the networks for somebody who has no channel yet. The best
	// known ones that work today come first and the rest on request; networks
	// still waiting for their approval stay one quiet line.
	import { tick } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { popularFirst } from '../channel-networks.ts';
	import { isHostedApp } from '../hosted.ts';
	import NetworkMark from '../network-mark.svelte';
	import ConnectGrid from './connect-grid.svelte';
	import RequestChannel from './request-channel.svelte';

	let {
		ready,
		comingSoon,
		title,
		enabled,
		note,
		onselect
	}: {
		ready: readonly P[];
		comingSoon: readonly P[];
		title: (provider: P) => string;
		enabled: (provider: P) => boolean;
		note: (provider: P) => string;
		onselect: (provider: P) => void;
	} = $props();

	const shownFirst = 8;
	let all = $state(false);
	let root = $state<HTMLElement>();
	const ordered = $derived(popularFirst(ready));
	const folded = $derived(!all && ordered.length > shownFirst);

	async function showAll() {
		all = true;
		await tick();
		// The button is gone, so the keyboard goes on at the first new network.
		root?.querySelectorAll<HTMLButtonElement>('li button')[shownFirst]?.focus();
	}
</script>

<div class="@container grid gap-4" bind:this={root} data-testid="first-networks">
	<ConnectGrid
		wide
		providers={folded ? ordered.slice(0, shownFirst) : ordered}
		{title}
		{enabled}
		{note}
		{onselect}
	/>
	{#if folded}
		<Button
			variant="ghost"
			size="sm"
			class="min-h-11 justify-self-center text-muted-foreground md:min-h-8"
			onclick={() => void showAll()}
			data-testid="first-networks-all"
		>
			{m.postmovo_first_channel_all({ count: ordered.length })}
			<ThemeIcon role="chevron-down" class="size-4" />
		</Button>
	{/if}
	{#if comingSoon.length}
		<div
			class="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-xs text-muted-foreground"
			data-testid="first-networks-coming"
		>
			<span>{m.accounts_provider_planned()}</span>
			<ul class="contents">
				{#each popularFirst(comingSoon) as provider (provider.platform)}
					<li class="flex items-center gap-1.5">
						<NetworkMark platform={provider.platform} class="size-3.5" />{title(provider)}
					</li>
				{/each}
			</ul>
		</div>
	{/if}
	<!-- A server of one's own starts without the networks that need app keys, so it says so at once. -->
	{#if all || !isHostedApp()}<RequestChannel />{/if}
</div>
