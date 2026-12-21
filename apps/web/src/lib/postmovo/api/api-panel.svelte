<script lang="ts">
	// PostMovo fork: Settings › API, after Buffer's API page. Personal access
	// holds the person's request usage, their own keys, a first request to copy
	// and the assistants and apps they approved; App clients holds the OAuth
	// clients they register for their own apps.
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions, mcpActivityQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Tabs from '@openpost/ui/components/tabs';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ConnectedApplicationsSettings from '#lib/components/settings/ConnectedApplicationsSettings.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import {
		registerSettingsInitialLoad,
		SETTINGS_INITIAL_LOAD_PARTICIPANT
	} from '#lib/settings-initial-load.svelte.ts';
	import { apiUsageQueryOptions, revokeAPIToken } from './api-access.ts';
	import { integrationTokens, personalKeys } from './api.ts';
	import AppClients from './app-clients.svelte';
	import CopyField from './copy-field.svelte';
	import KeysSection from './keys-section.svelte';
	import UsageCard from './usage-card.svelte';

	const DOCS_URL = 'https://postmovo.com/docs/automate/api';
	const HELP_URL = 'https://postmovo.com/docs/';
	const origin = globalThis.location?.origin ?? 'https://app.postmovo.com';
	const firstCall = `curl -H "Authorization: Bearer YOUR_API_KEY" ${origin}/api/v1/workspaces`;

	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const activityQuery = createQuery(() => mcpActivityQueryOptions(developerQueryAPI, 8));
	const usageQuery = createQuery(() => apiUsageQueryOptions());

	const reportTokens = registerSettingsInitialLoad(SETTINGS_INITIAL_LOAD_PARTICIPANT.apiTokens);
	const reportActivity = registerSettingsInitialLoad(SETTINGS_INITIAL_LOAD_PARTICIPANT.mcpActivity);
	$effect(() => reportTokens(tokensQuery.isPending));
	$effect(() => reportActivity(activityQuery.isPending));

	const tokens = $derived(tokensQuery.data ?? []);
	const keys = $derived(personalKeys(tokens));
	const integrations = $derived(integrationTokens(tokens));
	const tokensError = $derived(
		tokensQuery.error ? toUserMessage(tokensQuery.error, m.settings_tokens_load_failed()) : ''
	);
	const usage = $derived(usageQuery.data);
	const activity = $derived(activityQuery.data ?? []);
	const dateFormat = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));
	const timeFormat = $derived(
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeStyle: 'short' })
	);

	let tab = $state('personal');

	let pending = $state<{ id: string; name: string } | null>(null);
	let confirmOpen = $state(false);
	async function disconnect(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		try {
			await revokeAPIToken(pending.id);
			return { ok: true, successMessage: m.postmovo_integrations_disconnected() };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.settings_action_failed()) };
		}
	}
</script>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6" data-testid="api-panel">
	<div class="flex flex-wrap items-center gap-x-4 gap-y-3">
		<p class="min-w-0 flex-1 basis-64 text-sm text-muted-foreground">{m.postmovo_api_intro()}</p>
		<div class="flex flex-wrap gap-2">
			<Button
				variant="outline"
				class="[@media(pointer:coarse)]:min-h-11"
				href={DOCS_URL}
				target="_blank"
				rel="noreferrer"
				data-testid="api-docs"
			>
				<ThemeIcon role="code" class="size-4" aria-hidden="true" />
				{m.postmovo_api_docs()}
			</Button>
			<Button
				variant="outline"
				class="[@media(pointer:coarse)]:min-h-11"
				href={HELP_URL}
				target="_blank"
				rel="noreferrer"
			>
				<ThemeIcon role="help" class="size-4" aria-hidden="true" />
				{m.postmovo_help_center()}
			</Button>
		</div>
	</div>

	<Tabs.Root value={tab} onValueChange={(next) => (tab = next)}>
		<Tabs.List>
			<Tabs.Trigger value="personal" data-testid="api-tab-personal"
				>{m.postmovo_api_tab_personal()}</Tabs.Trigger
			>
			<Tabs.Trigger value="clients" data-testid="api-tab-clients"
				>{m.postmovo_api_tab_clients()}</Tabs.Trigger
			>
		</Tabs.List>

		<Tabs.Content value="personal" class="mt-6 flex flex-col gap-8">
			<p class="text-sm text-muted-foreground">{m.postmovo_api_personal_body()}</p>

			{#if usage?.metered}
				<UsageCard {usage} />
			{/if}

			{#if tokensError}
				<InlineNotice tone="error" message={tokensError}>
					{#snippet actions()}
						<Button variant="outline" size="sm" onclick={() => tokensQuery.refetch()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{:else if tokensQuery.isSuccess}
				<KeysSection {keys} limit={usage?.api_keys} />

				<section aria-labelledby="api-first-call">
					<h2 id="api-first-call" class="text-base font-semibold">{m.postmovo_api_first_call()}</h2>
					<p class="mt-1 mb-3 text-sm text-muted-foreground">{m.postmovo_api_first_call_body()}</p>
					<CopyField
						value={firstCall}
						label={m.postmovo_api_first_call()}
						testid="api-first-call"
					/>
				</section>

				<section aria-labelledby="api-integrations" data-testid="api-integrations">
					<div class="mb-3 flex flex-wrap items-center gap-x-3 gap-y-2">
						<div class="min-w-0 flex-1 basis-64">
							<h2 id="api-integrations" class="text-base font-semibold">
								{m.postmovo_api_integrations()}
							</h2>
							<p class="text-sm text-muted-foreground">{m.postmovo_api_integrations_body()}</p>
						</div>
						<Button
							variant="outline"
							class="[@media(pointer:coarse)]:min-h-11"
							href={resolveAppPath('/settings?tab=integrations')}
							>{m.postmovo_api_integrations_connect()}</Button
						>
					</div>
					{#if integrations.length === 0}
						<p
							class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground"
						>
							{m.postmovo_integrations_none()}
						</p>
					{:else}
						<ul class="flex flex-col gap-2">
							{#each integrations as connection (connection.id)}
								<li
									class="flex flex-wrap items-center gap-3 rounded-xl border p-4"
									data-testid="api-integration"
								>
									<div class="min-w-0 flex-1 basis-56">
										<p class="font-medium">{connection.name}</p>
										<p class="text-sm text-muted-foreground">
											{m.postmovo_integrations_connection_meta({
												date: dateFormat.format(new Date(connection.created_at)),
												access:
													connection.scope === 'mcp:read' || connection.scope === 'api:read'
														? m.postmovo_integrations_access_read()
														: m.postmovo_integrations_access_full()
											})}
										</p>
									</div>
									<Button
										variant="outline"
										size="sm"
										class="[@media(pointer:coarse)]:min-h-11"
										onclick={() => {
											pending = { id: connection.id, name: connection.name };
											confirmOpen = true;
										}}>{m.settings_disconnect()}</Button
									>
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				{#if activity.length > 0}
					<section aria-labelledby="api-activity" data-testid="api-activity">
						<h2 id="api-activity" class="mb-3 text-base font-semibold">
							{m.settings_mcp_activity()}
						</h2>
						<ul class="divide-y rounded-xl border">
							{#each activity as call (call.id)}
								<li class="flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-sm">
									<div class="min-w-0 flex-1 basis-56">
										<p class="truncate font-mono text-xs font-medium">{call.tool_name}</p>
										<p class="mt-0.5 text-xs text-muted-foreground">
											{timeFormat.format(new Date(call.created_at))}{call.client_name
												? ` · ${call.client_name}`
												: ''}
										</p>
									</div>
									<span
										class={[
											'rounded-md px-2 py-0.5 text-xs font-semibold',
											call.status === 'success'
												? 'bg-success/15 text-success-foreground'
												: 'bg-destructive/10 text-destructive'
										]}
										>{call.status === 'success'
											? m.settings_mcp_status_success()
											: m.settings_mcp_status_failed()}</span
									>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				<ConnectedApplicationsSettings />
			{/if}
		</Tabs.Content>

		<Tabs.Content value="clients" class="mt-6">
			<AppClients limit={usage?.app_clients} />
		</Tabs.Content>
	</Tabs.Root>
</div>

<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={m.postmovo_integrations_disconnect_title({ name: pending?.name ?? '' })}
	description={m.postmovo_integrations_disconnect_body()}
	confirmLabel={m.settings_disconnect()}
	onConfirm={disconnect}
/>
