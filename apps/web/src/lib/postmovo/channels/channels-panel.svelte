<script lang="ts">
	// PostMovo fork: Buffer's Settings › Channels. Every channel with its state,
	// Connect a channel, and per channel its posting schedule, Reconnect and
	// Disconnect, and Pause queue. Connecting reuses upstream's connect-only account flow.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client, type SocialAccount } from '#lib/api/client.ts';
	import { accountKindLabel } from '#lib/components/account-presentation.ts';
	import ConnectDialog from '#lib/components/compose/composer-connect-dialog.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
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
	import { queuePausesQueryOptions } from '../shell.ts';
	import ChannelRow from './channel-row.svelte';
	import { connectedAccountKind } from './connect-grid.ts';
	import QueuePauseConfirm from './queue-pause-confirm.svelte';
	import { resumeQueue } from './queue-pause.ts';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canConnect = $derived(workspace?.can_connect === true);
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const channels = $derived(accounts.data ?? []);
	const pauses = createQuery(() => ({
		...queuePausesQueryOptions(workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const pausedChannels = $derived(
		new Set((pauses.data ?? []).map((pause) => pause.social_account_id))
	);
	let pausing = $state.raw<SocialAccount>();
	let pauseOpen = $state(false);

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
		[
			getPlatformName(channel.platform),
			accountKindLabel(channel) || connectedAccountKind(channel.platform)
		]
			.filter(Boolean)
			.join(' · ');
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
			<ChannelRow
				{channel}
				name={channelName(channel)}
				kind={channelKind(channel)}
				paused={pausedChannels.has(channel.id)}
				{canConnect}
				onrefresh={() => openConnect(channel.platform)}
				onpause={() => {
					pausing = channel;
					pauseOpen = true;
				}}
				onresume={() => void resumeQueue(workspaceId, channel.id)}
				ondisconnect={() => {
					removing = channel;
					removeOpen = true;
				}}
			/>
		{/each}
	</ul>
{/if}

{#if pausing}
	<QueuePauseConfirm
		bind:open={pauseOpen}
		{workspaceId}
		channelId={pausing.id}
		channelName={channelName(pausing)}
	/>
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
