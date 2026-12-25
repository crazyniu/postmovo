<script lang="ts">
	// One connected account: whether its sign-in still works, until when, and
	// what the network allows.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { client, type SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryGET } from '#lib/query/transport.ts';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { getPlatformName, socialAccountHandle, socialAccountName } from '#lib/utils.ts';
	import type { ChannelGroup } from '../channel-groups/groups.ts';
	import { connectedAccountKind } from '../channels/connect-grid.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import ShortId from '../kit/short-id.svelte';
	import { networkType, networkTypeLabel } from './network-types.ts';

	let {
		open = $bindable(false),
		account,
		groups,
		needsReconnect,
		actions
	}: {
		open?: boolean;
		account: SocialAccount;
		groups: readonly ChannelGroup[];
		needsReconnect: boolean;
		actions: readonly MoreAction[];
	} = $props();

	const connection = createQuery(() => ({
		queryKey: ['postmovo', 'account-connection', account.id] as const,
		enabled: open,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_connections_details_failed(),
				request: (requestSignal) =>
					client.GET('/accounts/{account_id}/connection', {
						params: { path: { account_id: account.id } },
						signal: requestSignal
					})
			});
			return data;
		}
	}));
	const details = $derived(connection.data);
	const subtitle = $derived(
		[socialAccountHandle(account), getPlatformName(account.platform)].filter(Boolean).join(' · ')
	);
	const kind = $derived(connectedAccountKind(account));
	const day = (value: string) =>
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }).format(new Date(value));
	const daysUntil = (value: string) =>
		Math.max(0, Math.ceil((new Date(value).getTime() - Date.now()) / 86_400_000));
	const days = (count: number) =>
		new Intl.NumberFormat(getLocaleTag(), {
			style: 'unit',
			unit: 'day',
			unitDisplay: 'long'
		}).format(count);
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="connection-drawer">
		<Drawer.Header title={socialAccountName(account)} description={subtitle}>
			{#snippet picture()}
				<SocialAccountAvatar
					name={socialAccountName(account)}
					platform={account.platform}
					avatarUrl={account.account_avatar_url}
					size="lg"
				/>
			{/snippet}
			{#snippet badge()}
				{#if needsReconnect}
					<Badge variant="warning">{m.postmovo_connections_needs_reconnect()}</Badge>
				{:else}
					<Badge variant="success">{m.postmovo_connections_healthy()}</Badge>
				{/if}
			{/snippet}
			{#snippet actions()}
				{@render buttons()}
			{/snippet}
		</Drawer.Header>
		<Drawer.Body>
			<Panel title={m.postmovo_connections_connection()}>
				<PanelRow icon="tag" label={m.common_category()}
					>{networkTypeLabel(networkType(account.platform))}</PanelRow
				>
				{#if kind}
					<PanelRow icon="user" label={m.media_type()}>{kind}</PanelRow>
				{/if}
				<PanelRow icon="layout" label={m.postmovo_connections_groups()}
					>{groups.map((group) => group.name).join(', ') || m.common_none()}</PanelRow
				>
				<PanelRow icon="code" label={m.postmovo_connections_account_id()}
					><ShortId id={account.id} /></PanelRow
				>
				{#if account.connected_at}
					<PanelRow icon="calendar" label={m.postmovo_tools_connected()}
						>{day(account.connected_at)}</PanelRow
					>
				{/if}
			</Panel>
			{#if connection.error}
				<InlineNotice
					tone="error"
					message={toUserMessage(connection.error, m.postmovo_connections_details_failed())}
				/>
			{:else if !details}
				<Skeleton class="h-32 w-full" />
			{:else}
				<Panel title={m.postmovo_connections_sign_in()}>
					<PanelRow icon="security" label={m.postmovo_connections_valid()}>
						{#if needsReconnect || details.needs_reconnect}
							<span class="text-warning-foreground">{m.common_no()}</span>
						{:else}
							<span class="text-success-foreground">{m.common_yes()}</span>
						{/if}
					</PanelRow>
					{#if details.expires_at}
						<PanelRow icon="time" label={m.postmovo_connections_expires_in()}
							>{days(daysUntil(details.expires_at))}</PanelRow
						>
						<PanelRow icon="calendar" label={m.postmovo_connections_expires_on()}
							>{day(details.expires_at)}</PanelRow
						>
					{:else if details.renews_itself}
						<PanelRow icon="refresh" label={m.postmovo_connections_renewal()}
							>{m.image_ai_automatic()}</PanelRow
						>
					{/if}
					{#if details.renewed_at}
						<PanelRow icon="key" label={m.postmovo_connections_last_sign_in()}
							>{day(details.renewed_at)}</PanelRow
						>
					{/if}
					{#if details.checked_at}
						<PanelRow icon="history" label={m.postmovo_connections_checked()}
							>{formatActivityTime(details.checked_at)}</PanelRow
						>
					{/if}
				</Panel>
				{#if details.permissions?.length}
					<Panel title={m.postmovo_connections_permissions()}>
						<ul class="flex flex-wrap gap-2">
							{#each details.permissions as permission (permission)}
								<li class="max-w-full">
									<Badge variant="secondary" class="break-all">{permission}</Badge>
								</li>
							{/each}
						</ul>
					</Panel>
				{/if}
			{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>

{#snippet buttons()}
	{#each actions as action (action.id)}
		<Button
			variant="outline"
			class={action.destructive ? 'text-destructive' : undefined}
			disabled={Boolean(action.reason)}
			title={action.reason}
			onclick={action.run}
		>
			{action.label}
		</Button>
	{/each}
{/snippet}
