<script lang="ts">
	// What a developer needs beside a key: the two addresses, a first request and
	// a prompt for a coding agent to copy, and how much of the plan's requests is
	// used.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { docsIndexURL } from '../home/guide.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import Meter from '../kit/meter.svelte';
	import { createApiAddress, createMcpAddress } from '../service-addresses.svelte.ts';
	import { apiUsageQueryOptions } from './api-access.ts';

	let { open = $bindable(false) }: { open?: boolean } = $props();

	const DOCS_URL = 'https://postmovo.com/docs/automate/api';
	const apiAddress = createApiAddress();
	const mcpAddress = createMcpAddress();
	const firstCall = $derived(
		`curl -H "Authorization: Bearer $POSTMOVO_TOKEN" ${apiAddress.current}/workspaces`
	);
	const usageQuery = createQuery(() => apiUsageQueryOptions());
	const usage = $derived(usageQuery.data);
	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
	const windows = $derived(
		usage?.metered
			? [
					{ id: '15m', label: m.postmovo_api_usage_15m(), note: '', ...usage.quarter_hour },
					{ id: '24h', label: m.postmovo_api_usage_24h(), note: '', ...usage.day },
					{
						id: '30d',
						label: m.settings_instance_last_30_days(),
						note: m.postmovo_api_usage_per_channel({
							count: number.format(usage.month_per_channel),
							cap: number.format(usage.month_cap)
						}),
						...usage.month
					}
				]
			: []
	);
</script>

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="api-drawer">
		<Drawer.Header title={m.postmovo_settings_api()} description={m.postmovo_api_intro()} />
		<Drawer.Body>
			<Panel title={m.postmovo_api_address()}>
				<CopyLine
					value={apiAddress.current}
					label={m.postmovo_api_address()}
					testId="api-address"
				/>
			</Panel>
			<Panel title={m.postmovo_api_mcp_address()}>
				<CopyLine
					value={mcpAddress.current}
					label={m.postmovo_api_mcp_address()}
					testId="mcp-address"
				/>
			</Panel>
			<Panel title={m.postmovo_api_first_call()}>
				<div class="grid gap-2">
					<p class="text-muted-foreground">{m.postmovo_api_first_call_body()}</p>
					<CopyLine value={firstCall} label={m.postmovo_api_first_call()} />
				</div>
			</Panel>
			<Panel title={m.postmovo_home_coding_title()}>
				<CopyLine
					value={m.postmovo_home_coding_prompt({ docs: docsIndexURL, api: apiAddress.current })}
					label={m.postmovo_home_coding_title()}
				/>
			</Panel>
			{#if usage?.metered}
				<Panel title={m.media_filter_usage()} data-testid="api-usage">
					<div class="grid gap-3">
						{#each windows as window (window.id)}
							<div class="grid gap-1" data-testid="api-usage-{window.id}">
								<div class="flex items-baseline justify-between gap-3">
									<span>{window.label}</span>
									<span class="tabular-nums"
										>{number.format(window.used)} / {number.format(window.limit)}</span
									>
								</div>
								<Meter label={window.label} used={window.used} limit={window.limit} />
								{#if window.note}<p class="text-muted-foreground">{window.note}</p>{/if}
							</div>
						{/each}
						<p class="text-muted-foreground">{m.postmovo_api_usage_shared()}</p>
						{#if usage.plan !== 'agency'}
							<div class="flex items-center justify-between gap-3">
								<p class="text-muted-foreground">{m.postmovo_api_usage_more()}</p>
								<Button variant="outline" onclick={() => planDialog.show()}
									>{m.settings_instance_change_plan()}</Button
								>
							</div>
						{/if}
					</div>
				</Panel>
			{/if}
		</Drawer.Body>
		<Drawer.Footer>
			<Button variant="ghost" href={resolveAppPath('/settings?tab=integrations')}
				>{m.postmovo_api_integrations_connect()}</Button
			>
			<Button variant="outline" href={DOCS_URL} target="_blank" rel="noreferrer">
				{m.postmovo_api_docs()}<ThemeIcon role="external-link" class="size-4" />
			</Button>
		</Drawer.Footer>
	</Drawer.Content>
</Drawer.Root>
