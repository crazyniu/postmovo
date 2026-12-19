<script lang="ts">
	// PostMovo fork: Buffer's Settings › Channels. Every channel with its state,
	// Connect a channel, and per channel its posting schedule, Reconnect and
	// Disconnect. Connecting reuses upstream's connect-only account flow.
	import { goto } from '$app/navigation';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client, type SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { accountKindLabel } from '#lib/components/account-presentation.ts';
	import ConnectDialog from '#lib/components/compose/composer-connect-dialog.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { invalidateAccountMutationDependencies } from '#lib/query/accounts.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName } from '#lib/utils.ts';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canConnect = $derived(workspace?.can_connect === true);
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const channels = $derived(accounts.data ?? []);

	let connectOpen = $state(false);
	// Reconnect goes straight to the channel's network sign-in.
	let connectPlatform = $state('');
	function openConnect(platform = '') {
		connectPlatform = platform;
		connectOpen = true;
	}
	let removing = $state.raw<SocialAccount>();
	let removeOpen = $state(false);

	const channelName = (channel: SocialAccount) =>
		channel.alias || channel.account_username || getPlatformName(channel.platform);
	const channelKind = (channel: SocialAccount) =>
		[getPlatformName(channel.platform), accountKindLabel(channel)].filter(Boolean).join(' · ');
	// A sign-in shared with other channels stays; otherwise disconnecting removes it.
	const sharesSignIn = (channel: SocialAccount) => (channel.grant_destination_count ?? 0) > 1;

	function refresh() {
		void invalidateAccountMutationDependencies(queryClient, workspaceId);
		ui.refreshWorkspaceSetup();
	}

	async function confirmRemove(): Promise<DestructiveActionOutcome> {
		const channel = removing;
		if (!channel) return { ok: false };
		const path = { params: { path: { account_id: channel.id } } };
		const result = sharesSignIn(channel)
			? await client.DELETE('/accounts/{account_id}', path)
			: await client.DELETE('/accounts/{account_id}/grant', path);
		if (result.error) {
			return {
				ok: false,
				message: toUserMessage(apiProblem(result), m.accounts_disconnect_failed())
			};
		}
		refresh();
		showToast(m.postmovo_integrations_disconnected(), 'success');
		return { ok: true };
	}
</script>

<div class="mb-6 flex flex-wrap items-center gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">
		{#if accounts.isSuccess}
			{channels.length === 1
				? m.postmovo_channels_summary_one({ count: 1 })
				: m.postmovo_channels_summary({ count: channels.length })}
		{/if}
	</p>
	{#if canConnect && channels.length}
		<Button variant="focal" onclick={() => openConnect()}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_sidebar_connect_channel()}
		</Button>
	{/if}
</div>

{#if accounts.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-16 w-full" />{/each}
	</div>
{:else if accounts.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(accounts.error, m.postmovo_channels_load_failed())}
	/>
{:else if !channels.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
	>
		<ThemeIcon role="users" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.postmovo_channels_empty()}</p>
		{#if canConnect}
			<Button variant="focal" onclick={() => openConnect()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_sidebar_connect_channel()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="settings-channels">
		{#each channels as channel (channel.id)}
			{@const scheduleHref = resolveAppPath(`/channels/${encodeURIComponent(channel.id)}`)}
			<li class="flex flex-wrap items-center gap-3 px-4 py-3">
				<SocialAccountAvatar
					name={channelName(channel)}
					platform={channel.platform}
					avatarUrl={channel.account_avatar_url}
					size="default"
				/>
				<div class="min-w-0 flex-1">
					<p class="truncate text-sm font-medium">{channelName(channel)}</p>
					<p class="truncate text-xs text-muted-foreground">{channelKind(channel)}</p>
				</div>
				{#if channel.is_active}
					<span
						class="inline-flex items-center gap-1.5 rounded-full bg-success/15 px-2 py-0.5 text-xs font-medium text-success-foreground"
						><span class="size-1.5 rounded-full bg-success-foreground"
						></span>{m.postmovo_channels_connected()}</span
					>
				{:else}
					<span
						class="inline-flex items-center gap-1.5 rounded-full bg-destructive/10 px-2 py-0.5 text-xs font-medium text-destructive"
						><ThemeIcon role="unlink" class="size-3" />{m.postmovo_sidebar_reconnect()}</span
					>
					{#if canConnect}
						<Button variant="outline" size="sm" onclick={() => openConnect(channel.platform)}
							>{m.video_editor_gate_reconnect_cta()}</Button
						>
					{/if}
				{/if}
				<Button variant="ghost" size="sm" href={scheduleHref}>
					<ThemeIcon role="settings" class="size-4" />{m.common_settings()}
				</Button>
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button {...props} size="icon-sm" variant="ghost" aria-label={m.common_more_actions()}
								><ThemeIcon role="more-horizontal" class="size-4" /></Button
							>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content align="end" class="w-48">
						{#if canConnect}
							<DropdownMenu.Item onSelect={() => openConnect(channel.platform)}>
								<ThemeIcon role="refresh" class="size-4" />{m.video_editor_gate_reconnect_cta()}
							</DropdownMenu.Item>
						{/if}
						<DropdownMenu.Item onSelect={() => void goto(scheduleHref)}>
							<ThemeIcon role="time" class="size-4" />{m.settings_posting_schedule()}
						</DropdownMenu.Item>
						{#if canConnect}
							<DropdownMenu.Separator />
							<DropdownMenu.Item
								variant="destructive"
								onSelect={() => {
									removing = channel;
									removeOpen = true;
								}}
							>
								<ThemeIcon role="delete" class="size-4" />{m.settings_disconnect()}
							</DropdownMenu.Item>
						{/if}
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</li>
		{/each}
	</ul>
{/if}

{#if canConnect}
	<ConnectDialog bind:open={connectOpen} platform={connectPlatform} onConnected={refresh} />
{/if}

<DestructiveConfirmDialog
	bind:open={removeOpen}
	title={m.accounts_disconnect_destination_title({
		account: removing ? channelName(removing) : ''
	})}
	description={removing
		? sharesSignIn(removing)
			? m.accounts_disconnect_destination_body({
					count: removing.grant_destination_count ?? 0,
					account: channelName(removing)
				})
			: m.accounts_remove_connection_body({
					account: channelName(removing),
					platform: getPlatformName(removing.platform)
				})
		: ''}
	confirmLabel={m.settings_disconnect()}
	onConfirm={confirmRemove}
/>
