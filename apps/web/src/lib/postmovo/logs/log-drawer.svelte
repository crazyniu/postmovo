<script lang="ts">
	// One entry with everything that is known about it.
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';
	import IconTile from '../kit/icon-tile.svelte';
	import { logKindLabel, type LogDetail, type LogEntry } from './logs.ts';

	let {
		open = $bindable(false),
		entry,
		details,
		onresend
	}: {
		open?: boolean;
		entry: LogEntry;
		details: readonly LogDetail[];
		/** Sends the delivery again; absent when there is nothing to send. */
		onresend?: () => Promise<void>;
	} = $props();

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
			{#snippet picture()}<IconTile icon={entry.kind === 'webhook' ? 'swap' : 'code'} />{/snippet}
			{#snippet badge()}<Badge variant={entry.tone}>{entry.status}</Badge>{/snippet}
			{#snippet actions()}
				<Button variant="outline" onclick={() => void copyText(everything)}>
					<ThemeIcon role="copy" class="size-4" />{m.postmovo_logs_copy_all()}
				</Button>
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
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
