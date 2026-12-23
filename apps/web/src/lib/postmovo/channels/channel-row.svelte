<script lang="ts">
	// PostMovo fork: one channel in Settings › Channels. Healthy channels stay
	// quiet; a channel shows a status only when it needs something: Requires
	// refreshing with Refresh beside it, or Queue paused.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { goto } from '$app/navigation';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { channelNeedsReconnect } from '#lib/postmovo/shell.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		channel,
		name,
		kind,
		paused,
		canConnect,
		canDisconnect,
		onrefresh,
		onpause,
		onresume,
		ondisconnect
	}: {
		channel: SocialAccount;
		name: string;
		kind: string;
		paused: boolean;
		canConnect: boolean;
		canDisconnect: boolean;
		onrefresh: () => void;
		onpause: () => void;
		onresume: () => void;
		ondisconnect: () => void;
	} = $props();

	const settingsHref = $derived(resolveAppPath(`/channels/${encodeURIComponent(channel.id)}`));
</script>

<li class="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3" data-testid="settings-channel">
	<SocialAccountAvatar
		{name}
		platform={channel.platform}
		avatarUrl={channel.account_avatar_url}
		size="default"
	/>
	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-medium">{name}</p>
		<p class="truncate text-xs text-muted-foreground">{kind}</p>
	</div>
	{#if channelNeedsReconnect(channel)}
		<span
			class="inline-flex items-center gap-1.5 text-xs font-medium text-warning-foreground"
			data-testid="settings-channel-refresh-needed"
			><ProtectedIcon icon="warning" class="size-3.5" />{m.postmovo_channels_needs_refresh()}</span
		>
		{#if canConnect}
			<Button variant="outline" size="sm" onclick={onrefresh}>{m.common_refresh()}</Button>
		{/if}
	{:else if paused}
		<span
			class="inline-flex items-center gap-1.5 rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground"
			><ProtectedIcon icon="pause" class="size-3" />{m.postmovo_queue_paused_chip()}</span
		>
	{/if}
	<div class="ms-auto flex items-center gap-1">
		<Tip label={m.common_settings()} side="top">
			{#snippet trigger(tipProps)}
				<Button
					{...tipProps}
					size="icon-sm"
					variant="ghost"
					href={settingsHref}
					aria-label={m.common_settings()}><ThemeIcon role="settings" class="size-4" /></Button
				>
			{/snippet}
		</Tip>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} size="icon-sm" variant="ghost" aria-label={m.common_more_actions()}
						><ThemeIcon role="more-horizontal" class="size-4" /></Button
					>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-52">
				{#if canConnect}
					{#if paused}
						<DropdownMenu.Item onSelect={onresume}>
							<ProtectedIcon icon="play" class="size-4" />{m.video_editor_queue_resume()}
						</DropdownMenu.Item>
					{:else}
						<DropdownMenu.Item onSelect={onpause}>
							<ProtectedIcon icon="pause" class="size-4" />{m.video_editor_queue_pause()}
						</DropdownMenu.Item>
					{/if}
					<DropdownMenu.Item onSelect={onrefresh}>
						<ThemeIcon role="refresh" class="size-4" />{m.postmovo_channel_refresh()}
					</DropdownMenu.Item>
				{/if}
				<DropdownMenu.Item onSelect={() => void goto(settingsHref)}>
					<ThemeIcon role="time" class="size-4" />{m.settings_posting_schedule()}
				</DropdownMenu.Item>
				{#if canDisconnect}
					<DropdownMenu.Separator />
					<DropdownMenu.Item variant="destructive" onSelect={ondisconnect}>
						<ThemeIcon role="delete" class="size-4" />{m.settings_disconnect()}
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
</li>
