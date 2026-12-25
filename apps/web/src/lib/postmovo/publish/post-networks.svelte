<script lang="ts">
	// The channels a post goes to, as a row of marks: the networks alone in a
	// table, with the channel's picture on a card. A mark leads to the post on its
	// network; resting on it says which channel it is, how the post stands there
	// and what went wrong.
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { andMore, commaList } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import PlatformTile from '../platform-tile.svelte';
	import type { PostChannel } from './post-views.ts';

	let {
		channels,
		pictures = false,
		onopen,
		none = '–'
	}: {
		channels: readonly PostChannel[];
		/** The channels' own pictures, with the network in the corner. */
		pictures?: boolean;
		/** A mark that leads nowhere opens the post, where the whole card does. */
		onopen?: () => void;
		/** Shown for a post without a channel. */
		none?: string;
	} = $props();

	const shown = 5;
	const says = (channel: PostChannel) =>
		[`${channel.name} · ${channel.status}`, channel.problem].filter(Boolean).join('\n');
</script>

{#snippet mark(channel: PostChannel)}
	{#if pictures}
		<SocialAccountAvatar
			name={channel.name}
			platform={channel.platform}
			avatarUrl={channel.avatarUrl}
		/>
	{:else}
		<PlatformTile platform={channel.platform} glyph={11} class="size-4.5 rounded-sm" />
	{/if}
{/snippet}

<span class={['flex items-center', pictures ? 'gap-1.5' : 'gap-1']}>
	{#each channels.slice(0, shown) as channel (channel.id)}
		{#if channel.url}
			<a
				data-above
				href={channel.url}
				target="_blank"
				rel="noopener noreferrer"
				class="rounded-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
				aria-label="{m.publication_view_on_platform({
					platform: getPlatformName(channel.platform)
				})}: {channel.name}"
				title={says(channel)}
				data-testid="post-network-link">{@render mark(channel)}</a
			>
		{:else if onopen}
			<!-- The card's own button opens the same for the keyboard. -->
			<button
				type="button"
				data-above
				tabindex="-1"
				aria-hidden="true"
				title={says(channel)}
				onclick={onopen}>{@render mark(channel)}</button
			>
		{:else}<span title={says(channel)}>{@render mark(channel)}</span>{/if}
	{:else}<span class="text-muted-foreground">{none}</span>{/each}
	{#if channels.length > shown}
		<span class="text-muted-foreground tabular-nums">{andMore(channels.length - shown)}</span>
	{/if}
	<span class="sr-only">{commaList(channels.map((channel) => channel.name))}</span>
</span>
