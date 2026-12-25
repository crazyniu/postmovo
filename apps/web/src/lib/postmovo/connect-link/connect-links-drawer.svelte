<script lang="ts">
	// Links that let somebody else connect a channel here: made for a network or
	// for any, sent by hand, used once.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { dayCount } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { popularFirst } from '../channel-networks.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import { copyText } from '../kit/copy.ts';
	import DataTable from '../kit/data-table.svelte';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { createPostDates } from '../publish/post-dates.ts';
	import {
		connectLinkDays,
		connectLinksQueryOptions,
		createConnectLink,
		revokeConnectLink,
		usualConnectLinkDays,
		type ConnectLink
	} from './links.ts';

	let { open = $bindable(false), workspaceId }: { open?: boolean; workspaceId: string } = $props();
	const uid = $props.id();

	const links = createQuery(() => ({
		...connectLinksQueryOptions(workspaceId),
		enabled: open && Boolean(workspaceId)
	}));
	const networks = $derived(
		popularFirst((links.data?.platforms ?? []).map((platform) => ({ platform })))
	);
	const rows = $derived(links.data?.items ?? []);

	let network = $state('');
	let days = $state(String(usualConnectLinkDays));
	let creating = $state(false);
	async function create(event: SubmitEvent) {
		event.preventDefault();
		if (creating) return;
		creating = true;
		try {
			await createConnectLink(workspaceId, network ? [network] : [], Number(days));
		} finally {
			creating = false;
		}
	}

	const dates = $derived(createPostDates(workspaceCtx.settings.timezone || 'UTC'));
	const used = (link: ConnectLink) => link.status === 'connected';
	const works = (link: ConnectLink) => !used(link) && link.status !== 'expired';
	/** A used link names the network that was chosen; a link for several says so. */
	const nameOf = (link: ConnectLink) => {
		const offered = link.platforms ?? [];
		const one = link.platform || (offered.length === 1 ? offered[0] : '');
		return one ? getPlatformName(one) : m.postmovo_connect_links_any();
	};
	const columns: TableColumn<ConnectLink>[] = $derived([
		{
			id: 'network',
			label: m.analytics_export_group_platform(),
			text: nameOf,
			fill: true,
			by: nameOf
		},
		{ id: 'status', label: m.common_status(), cell: status },
		{
			id: 'expires',
			label: m.settings_expires(),
			text: (link: ConnectLink) => (used(link) ? '–' : dates.moment(link.expires_at)),
			by: (link: ConnectLink) => timeOf(link.expires_at)
		},
		{ id: 'copy', label: '', cell: copy, end: true }
	]);

	let revoking = $state.raw<ConnectLink>();
	let revokeOpen = $state(false);
	const actions = (link: ConnectLink): MoreAction[] =>
		works(link)
			? [
					{
						id: 'revoke',
						label: m.postmovo_api_revoke(),
						icon: 'delete',
						destructive: true,
						run: () => {
							revoking = link;
							revokeOpen = true;
						}
					}
				]
			: [];
	async function revoke(): Promise<DestructiveActionOutcome> {
		if (!revoking) return { ok: false };
		try {
			await revokeConnectLink(workspaceId, revoking.id);
			return { ok: true, successMessage: m.postmovo_connect_link_revoked() };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_api_revoke_failed()) };
		}
	}
</script>

{#snippet status(link: ConnectLink)}
	{#if used(link)}
		<Badge variant="success">{m.postmovo_tools_connected()}</Badge>
	{:else if works(link)}
		<Badge variant="info">{m.postmovo_connect_links_open()}</Badge>
	{:else}
		<Badge variant="secondary">{m.settings_token_status_expired()}</Badge>
	{/if}
{/snippet}
{#snippet copy(link: ConnectLink)}
	{@const url = link.url}
	{#if url}
		<Button variant="outline" size="sm" onclick={() => void copyText(url)}>
			<ThemeIcon role="copy" class="size-4" />{m.common_copy_link()}
		</Button>
	{/if}
{/snippet}

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="connect-links-drawer">
		<Drawer.Header
			title={m.postmovo_connect_links()}
			description={m.postmovo_connect_links_hint()}
		/>
		<Drawer.Body>
			{#if links.error && !links.data}
				<InlineNotice
					tone="error"
					message={toUserMessage(links.error, m.postmovo_connect_links_failed())}
				/>
			{:else}
				<form class="flex flex-wrap items-end gap-3" onsubmit={create}>
					<FormField
						id={`${uid}-network`}
						label={m.analytics_export_group_platform()}
						class="min-w-40 flex-1"
					>
						{#snippet children({ id })}
							<AppSelect
								{id}
								bind:value={network}
								options={[
									{ value: '', label: m.postmovo_connect_links_any() },
									...networks.map(({ platform }) => ({
										value: platform,
										label: getPlatformName(platform)
									}))
								]}
							/>
						{/snippet}
					</FormField>
					<FormField id={`${uid}-days`} label={m.postmovo_connect_links_for()} class="w-32">
						{#snippet children({ id })}
							<AppSelect
								{id}
								bind:value={days}
								options={connectLinkDays.map((count) => ({
									value: String(count),
									label: dayCount(count)
								}))}
							/>
						{/snippet}
					</FormField>
					<Button type="submit" disabled={creating || !networks.length}>
						<ThemeIcon role="link" class="size-4" />{m.links_create()}
					</Button>
				</form>
				{#if rows.length}
					<DataTable
						label={m.postmovo_connect_links()}
						{rows}
						{columns}
						rowId={(link) => link.id}
						rowName={nameOf}
						{actions}
						muted={(link) => !works(link)}
						testId="connect-links"
						rowTestId="connect-link"
					/>
				{/if}
			{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>

<DestructiveConfirmDialog
	bind:open={revokeOpen}
	title={m.postmovo_connect_link_revoke_title()}
	description={m.postmovo_connect_link_revoke_body()}
	confirmLabel={m.postmovo_api_revoke()}
	onConfirm={revoke}
/>
