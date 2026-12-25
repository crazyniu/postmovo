<script lang="ts">
	// One entry with everything that is known about it. A webhook delivery adds
	// what was sent and what the endpoint answered.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';
	import IconTile from '../kit/icon-tile.svelte';
	import { webhookDeliveryQueryOptions } from '../webhooks/api.ts';
	import { deliveryCurl } from '../webhooks/curl.ts';
	import { logKindLabel, type LogDetail, type LogEntry, type LogKind } from './logs.ts';
	import LogText from './log-text.svelte';

	let {
		open = $bindable(false),
		entry,
		details,
		workspaceId,
		onresend
	}: {
		open?: boolean;
		entry: LogEntry;
		details: readonly LogDetail[];
		workspaceId: string;
		/** Sends the delivery again; absent when there is nothing to send. */
		onresend?: () => Promise<void>;
	} = $props();

	const icons = {
		webhook: 'swap',
		publishing: 'send',
		connection: 'link',
		tool: 'code'
	} satisfies Record<LogKind, ThemeIconRole>;
	const delivery = createQuery(() =>
		webhookDeliveryQueryOptions(
			workspaceId,
			open && entry.kind === 'webhook' ? entry.record.id : ''
		)
	);

	let sending = $state(false);
	async function resend() {
		if (sending || !onresend) return;
		sending = true;
		try {
			await onresend();
		} finally {
			sending = false;
		}
	}
	const everything = $derived(
		[
			entry.activity,
			...details.map((detail) => `${detail.label}: ${detail.value}`),
			...(entry.error ? [`${m.postmovo_logs_error()}: ${entry.error}`] : [])
		].join('\n')
	);
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="log-drawer">
		<Drawer.Header title={entry.activity} description={logKindLabel(entry.kind)}>
			{#snippet picture()}<IconTile icon={icons[entry.kind]} />{/snippet}
			{#snippet badge()}<Badge variant={entry.tone}>{entry.status}</Badge>{/snippet}
			{#snippet actions()}
				<Button variant="outline" onclick={() => void copyText(everything)}>
					<ThemeIcon role="copy" class="size-4" />{m.postmovo_logs_copy_all()}
				</Button>
				{#if entry.record.post_id}
					<Button
						variant="outline"
						href={resolveAppPath(`/publications/${encodeURIComponent(entry.record.post_id)}`)}
					>
						{m.common_open_post()}
					</Button>
				{/if}
				{#if entry.record.account_id}
					<Button
						variant="outline"
						href={resolveAppPath(
							`/connections?account_id=${encodeURIComponent(entry.record.account_id)}`
						)}
					>
						{m.postmovo_logs_open_channel()}
					</Button>
				{/if}
				{#if delivery.data}
					{@const sent = delivery.data}
					<Button variant="outline" onclick={() => void copyText(deliveryCurl(sent))}>
						<ThemeIcon role="code" class="size-4" />{m.postmovo_logs_copy_curl()}
					</Button>
				{/if}
				{#if onresend}
					<Button variant="outline" disabled={sending} onclick={() => void resend()}>
						<ThemeIcon role="refresh" class="size-4" />{m.settings_invitation_resend()}
					</Button>
				{/if}
			{/snippet}
		</Drawer.Header>
		<Drawer.Body>
			{#if entry.error}<InlineNotice tone="error" message={entry.error} />{/if}
			<Panel>
				{#each details as detail (detail.id)}
					<PanelRow label={detail.label}>
						{#if detail.copy}
							<span class="flex min-w-0 items-center gap-1">
								<span class="min-w-0 font-mono break-all">{detail.value}</span>
								<Button
									variant="ghost"
									size="icon-sm"
									aria-label={`${m.common_copy()}: ${detail.label}`}
									title={m.common_copy()}
									onclick={() => void copyText(detail.value)}
								>
									<ThemeIcon role="copy" class="size-3.5" />
								</Button>
							</span>
						{:else}
							{detail.value}
						{/if}
					</PanelRow>
				{/each}
			</Panel>
			{#if entry.kind === 'webhook'}
				{#if delivery.error}
					<InlineNotice
						tone="error"
						message={toUserMessage(delivery.error, m.postmovo_logs_delivery_failed())}
					/>
				{:else if delivery.data}
					<LogText label={m.postmovo_logs_payload()} text={delivery.data.payload} />
					{#if delivery.data.response_body}
						<LogText label={m.postmovo_logs_answer()} text={delivery.data.response_body} />
					{/if}
				{/if}
			{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
