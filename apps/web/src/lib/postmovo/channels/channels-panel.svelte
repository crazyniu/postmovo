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
	import ConnectDialog from '#lib/components/compose/composer-connect-dialog.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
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
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { queuePausesQueryOptions } from '../shell.ts';
	import ChannelRow from './channel-row.svelte';
	import { connectedAccountKind } from './connect-grid.ts';
	import ConnectionReturn from './connection-return.svelte';
	import QueuePauseConfirm from './queue-pause-confirm.svelte';
	import { resumeQueue } from './queue-pause.ts';
	import SettingsHeading from '../settings/settings-heading.svelte';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canConnect = $derived(workspace?.can_connect === true);
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const channels = $derived(accounts.data ?? []);
	// Buffer's "Get to know your plan" and "3/3 channels connected", for
	// organizations that do not pay yet.
	const plan = createPlanStanding(() => workspaceId);
	const planShown = $derived(plan.loaded && plan.enabled && !plan.paid);
	const usedChannels = $derived(plan.usedChannels ?? channels.length);
	const channelLimit = $derived(planShown && !plan.trialActive ? plan.channelLimit : undefined);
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
		[getPlatformName(channel.platform), connectedAccountKind(channel)].filter(Boolean).join(' · ');
	// A sign-in shared with other channels stays; otherwise disconnecting removes it.
	const sharesSignIn = (channel: SocialAccount) => (channel.grant_destination_count ?? 0) > 1;
	// Zernio holds the sign-in of its channels, so there is none here to remove.
	const usesZernio = (channel: SocialAccount) => channel.publishing_backend === 'zernio';
	const canDisconnect = (channel: SocialAccount) =>
		usesZernio(channel) ? workspace?.role === 'admin' : workspace?.can_edit === true;
	function removalDescription(channel: SocialAccount) {
		const account = channelName(channel);
		if (usesZernio(channel)) return m.accounts_zernio_disconnect_body({ account });
		if (sharesSignIn(channel))
			return m.accounts_disconnect_destination_body({
				count: channel.grant_destination_count ?? 0,
				account
			});
		return m.accounts_remove_connection_body({
			account,
			platform: getPlatformName(channel.platform)
		});
	}

	function refresh() {
		void invalidateAccountMutationDependencies(queryClient, workspaceId);
		ui.refreshWorkspaceSetup();
	}

	async function confirmRemove(): Promise<DestructiveActionOutcome> {
		const channel = removing;
		if (!channel) return { ok: false };
		const path = { params: { path: { account_id: channel.id } } };
		const result =
			usesZernio(channel) || sharesSignIn(channel)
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

<ConnectionReturn />

{#if planShown}
	<section class="mb-6 rounded-xl bg-muted/60 p-4" data-testid="channels-plan-card">
		<h2 class="flex items-center gap-2 text-sm font-semibold">
			<ThemeIcon role="launch" class="size-4" />{m.postmovo_plan_know_title()}
		</h2>
		<p class="mt-1 text-sm text-muted-foreground">
			{#if plan.trialActive}
				{plan.trialDaysLeft > 1
					? m.postmovo_plan_current_trial({ days: plan.trialDaysLeft })
					: m.postmovo_plan_current_trial_one()}
			{:else}
				{m.postmovo_plan_current_free({ count: plan.channelLimit ?? 0 })}
			{/if}
		</p>
		{#if plan.canManage}
			<Button variant="outline" size="sm" class="mt-3" onclick={() => planDialog.show()}>
				{m.postmovo_plan_upgrade()}
			</Button>
		{/if}
	</section>
{/if}

<SettingsHeading>
	{#snippet meta()}
		{#if accounts.isSuccess}
			{#if channelLimit !== undefined}
				<p data-testid="channels-usage">
					{m.postmovo_usage_title({ used: usedChannels, limit: channelLimit })}
				</p>
				{#if channelLimit <= 12}
					<span class="flex gap-1" aria-hidden="true">
						{#each Array.from({ length: channelLimit }, (_, index) => index) as index (index)}
							<span
								class={[
									'h-1.5 w-5 rounded-full',
									index < usedChannels ? 'bg-primary' : 'bg-muted-foreground/25'
								]}
							></span>
						{/each}
					</span>
				{/if}
			{:else}
				<p>
					{channels.length === 1
						? m.postmovo_channels_summary_one({ count: 1 })
						: m.postmovo_channels_summary({ count: channels.length })}
				</p>
			{/if}
		{/if}
	{/snippet}
	{#snippet actions()}
		{#if canConnect && channels.length}
			<Button variant="focal" onclick={() => openConnect()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_sidebar_connect_channel()}
			</Button>
		{/if}
	{/snippet}
</SettingsHeading>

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
	<EmptyState
		themeIconRole="users"
		title={m.postmovo_channels_empty()}
		actionLabel={canConnect ? m.postmovo_sidebar_connect_channel() : undefined}
		onAction={() => openConnect()}
		primary
	/>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="settings-channels">
		{#each channels as channel (channel.id)}
			<ChannelRow
				{channel}
				name={channelName(channel)}
				kind={channelKind(channel)}
				paused={pausedChannels.has(channel.id)}
				{canConnect}
				canDisconnect={canDisconnect(channel)}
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
	description={removing ? removalDescription(removing) : ''}
	confirmLabel={m.settings_disconnect()}
	onConfirm={confirmRemove}
/>
