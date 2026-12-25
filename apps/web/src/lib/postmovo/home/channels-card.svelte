<script lang="ts">
	// The channels of the workspace, and the way to connect more.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import PlatformTile from '../platform-tile.svelte';
	import HomeCard from './home-card.svelte';

	let {
		channels,
		none,
		canConnect
	}: {
		channels: readonly SocialAccount[];
		/** The list is loaded, and it is empty. */
		none: boolean;
		canConnect: boolean;
	} = $props();

	/** With no channel yet, a network in the picture starts its sign-in. */
	const startsHere = $derived(none && canConnect);

	const shown = 6;
	const allHref = resolveAppPath('/connections');

	const tiles = [
		{ platform: 'telegram', side: 34, x: -11.6, y: 1.5, turn: -12 },
		{ platform: 'tiktok', side: 50, x: -8.6, y: 3.1, turn: 14 },
		{ platform: 'youtube', side: 58, x: -4.1, y: 4.9, turn: -12 },
		{ platform: 'pinterest', side: 68, x: 0.2, y: 3.6, turn: 11 },
		{ platform: 'discord', side: 50, x: 6, y: 2.7, turn: -8 },
		{ platform: 'bluesky', side: 34, x: 9.8, y: 0.8, turn: 16 }
	];
	const tags: readonly {
		icon: ThemeIconRole;
		name: string;
		x: number;
		y: number;
		turn: number;
		/** Its end stands at x, not its start. */
		end?: boolean;
	}[] = [
		{ icon: 'send', name: m.common_posts(), x: -6.4, y: 1.2, turn: -9 },
		{ icon: 'analytics', name: m.common_analytics(), x: 3.2, y: 0.9, turn: 6 },
		{ icon: 'inbox', name: m.common_inbox(), x: -5, y: 7.4, turn: 3, end: true }
	];
</script>

{#snippet tile(platform: string, side: number)}
	<span class="block overflow-hidden" style:width="{side}px" style:height="{side}px">
		<PlatformTile {platform} glyph={side} class="size-full" />
	</span>
{/snippet}
{#snippet networks()}
	{#each tags as tag (tag.icon)}
		<span
			data-slot="picture-piece"
			data-end={tag.end ? '' : undefined}
			aria-hidden="true"
			style:--x="{tag.x}rem"
			style:--y="{tag.y}rem"
			style:--turn="{tag.turn}deg"
		>
			<span data-slot="name-tag"><ThemeIcon role={tag.icon} class="size-3.5" />{tag.name}</span>
		</span>
	{/each}
	{#each tiles as { platform, side, x, y, turn } (platform)}
		<span data-slot="picture-piece" style:--x="{x}rem" style:--y="{y}rem" style:--turn="{turn}deg">
			{#if startsHere}
				{@const label = m.postmovo_connect_network({ network: getPlatformName(platform) })}
				<button
					type="button"
					data-slot="picture-tile"
					title={label}
					aria-label={label}
					onclick={() => connectDialog.show(platform)}>{@render tile(platform, side)}</button
				>
			{:else}
				<span data-slot="picture-tile">{@render tile(platform, side)}</span>
			{/if}
		</span>
	{/each}
{/snippet}

<HomeCard
	icon="share"
	name={m.postmovo_sidebar_channels()}
	picture={networks}
	pictureActs={startsHere}
	testId="home-channels"
>
	<div class="grid gap-1">
		<h2 class="font-medium">
			{none ? m.postmovo_first_channel_title() : m.postmovo_home_channels_title()}
		</h2>
		<p class="text-muted-foreground">
			{none && !canConnect ? m.postmovo_first_channel_ask() : m.postmovo_home_channels_body()}
		</p>
	</div>
	<div class="flex min-h-8 items-center gap-3">
		{#if canConnect}
			<Button
				variant={none ? 'default' : 'outline'}
				onclick={() => connectDialog.show()}
				data-testid="home-connect">{m.common_connect()}</Button
			>
		{/if}
		{#if channels.length > 0}
			<a href={allHref} class="flex items-center gap-1.5" data-testid="home-connected">
				{#each channels.slice(0, shown) as channel (channel.id)}
					<span title={destinationAccountLabel(channel)}>
						<SocialAccountAvatar
							name={destinationAccountLabel(channel)}
							platform={channel.platform}
							avatarUrl={channel.account_avatar_url}
							size="sm"
						/>
					</span>
				{/each}
				<span class="ps-1 text-muted-foreground hover:text-foreground"
					>{m.postmovo_home_channels_count({ count: channels.length })}</span
				>
			</a>
		{/if}
	</div>
</HomeCard>
