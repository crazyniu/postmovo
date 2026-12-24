<script lang="ts">
	// PostMovo fork: Settings › Integrations, after Buffer's Claude page. The
	// customer pastes one server URL and approves; there are no OAuth apps to
	// create. Active AI connections are listed with Disconnect.
	import type { Snippet } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions, developerQueryKeys } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Tabs from '@openpost/ui/components/tabs';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryClient } from '#lib/query/client.ts';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { showToast } from '#lib/toast.ts';
	import ConnectedApplicationsSettings from '#lib/components/settings/ConnectedApplicationsSettings.svelte';
	import { integrationTokens } from '../api/api.ts';
	import { canWrite, claudeCodeCommand, isClaudeConnection } from './connections.ts';
	import { createMcpAddress } from '../service-addresses.svelte.ts';
	import SettingsHeading from '../settings/settings-heading.svelte';

	const docsBase = 'https://postmovo.com/docs/mcp';
	const mcpAddress = createMcpAddress();
	const serverURL = $derived(mcpAddress.current);
	const command = $derived(claudeCodeCommand(serverURL));
	const prompts = [
		m.postmovo_integrations_prompt_week(),
		m.postmovo_integrations_prompt_write(),
		m.postmovo_integrations_prompt_failed()
	];

	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const connections = $derived(integrationTokens(tokensQuery.data ?? []));
	const claudeCount = $derived(connections.filter(isClaudeConnection).length);
	const loadError = $derived(
		tokensQuery.error ? toUserMessage(tokensQuery.error, m.settings_tokens_load_failed()) : ''
	);
	const dateFormat = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));

	let claudeTab = $state('web');
	let pending = $state<{ id: string; name: string } | null>(null);
	let confirmOpen = $state(false);

	async function copy(value: string) {
		try {
			await writeClipboardText(value);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}

	async function disconnect(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		try {
			const result = await client.DELETE('/api-tokens/{id}', {
				params: { path: { id: pending.id } }
			});
			if (result.error !== undefined) throw apiProblem(result);
			await queryClient.invalidateQueries({ queryKey: developerQueryKeys.apiTokens() });
			return { ok: true, successMessage: m.postmovo_integrations_disconnected() };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.settings_action_failed()) };
		}
	}
</script>

<SettingsHeading intro={m.postmovo_integrations_intro()} />

<div class="flex flex-col gap-6">
	<section class="rounded-xl border p-4 sm:p-5" aria-labelledby="integration-claude">
		<div class="flex flex-wrap items-start gap-3">
			<div class="min-w-0 flex-1">
				<h2 id="integration-claude" class="text-base font-semibold">Claude</h2>
				<p class="font-medium">{m.postmovo_integrations_claude_title()}</p>
				<p class="mt-1 text-sm text-muted-foreground">{m.postmovo_integrations_claude_body()}</p>
			</div>
			{#if claudeCount > 0}
				<Badge tone="success" class="shrink-0">
					{m.postmovo_integrations_connected_count({ count: claudeCount })}
				</Badge>
			{/if}
		</div>

		<Tabs.Root value={claudeTab} onValueChange={(next) => (claudeTab = next)} class="mt-4">
			<Tabs.List>
				<Tabs.Trigger value="web">{m.postmovo_integrations_claude_web()}</Tabs.Trigger>
				<Tabs.Trigger value="code">Claude Code</Tabs.Trigger>
			</Tabs.List>
		</Tabs.Root>

		<ol class="mt-4 flex flex-col gap-4">
			{#if claudeTab === 'web'}
				{@render step(1, m.postmovo_integrations_web_step_open(), stepOpenBody)}
				{@render step(2, m.postmovo_integrations_web_step_paste(), stepPasteBody)}
				{@render step(3, m.postmovo_integrations_web_step_approve(), undefined)}
			{:else}
				{@render step(1, m.postmovo_integrations_code_step_add(), stepCommandBody)}
				{@render step(2, m.postmovo_integrations_code_step_sign_in(), undefined)}
			{/if}
		</ol>

		<div class="mt-5 border-t pt-4">
			<h3 class="text-sm font-semibold">{m.postmovo_integrations_try_it()}</h3>
			<ul class="mt-2 flex flex-col gap-2">
				{#each prompts as prompt (prompt)}
					<li class="flex items-center gap-2 rounded-lg bg-muted px-3 py-2 text-sm">
						<span class="min-w-0 flex-1">{prompt}</span>
						<Button
							variant="ghost"
							size="icon-sm"
							class="size-11 shrink-0 md:size-8"
							aria-label={m.common_copy()}
							onclick={() => void copy(prompt)}
						>
							<ThemeIcon role="copy" class="size-4" />
						</Button>
					</li>
				{/each}
			</ul>
			<p class="mt-3 text-xs text-muted-foreground">{m.postmovo_integrations_check_posts()}</p>
		</div>
	</section>

	<section aria-labelledby="integration-others" class="flex flex-col gap-2">
		<h2 id="integration-others" class="sr-only">{m.postmovo_integrations_other_clients()}</h2>
		{@render clientRow('ChatGPT', m.postmovo_integrations_chatgpt(), `${docsBase}/chatgpt`)}
		{@render clientRow(
			m.postmovo_integrations_other_clients(),
			m.postmovo_integrations_other_body(),
			docsBase
		)}
	</section>

	<section aria-labelledby="integration-connections">
		<h2 id="integration-connections" class="mb-2 text-base font-semibold">
			{m.postmovo_integrations_active()}
		</h2>
		{#if loadError}
			<InlineNotice tone="error" message={loadError} />
		{:else if tokensQuery.isSuccess && connections.length === 0}
			<p class="rounded-lg border bg-muted/30 p-4 text-sm text-muted-foreground">
				{m.postmovo_integrations_none()}
			</p>
		{:else}
			<ul class="flex flex-col gap-2" data-testid="ai-connections">
				{#each connections as connection (connection.id)}
					<li class="flex flex-wrap items-center gap-3 rounded-lg border px-4 py-3">
						<div class="min-w-0 flex-1">
							<p class="font-medium">{connection.name}</p>
							<p class="text-sm text-muted-foreground">
								{m.postmovo_integrations_connection_meta({
									date: dateFormat.format(new Date(connection.created_at)),
									access: canWrite(connection)
										? m.postmovo_integrations_access_full()
										: m.postmovo_integrations_access_read()
								})}
							</p>
						</div>
						<Button
							variant="outline"
							size="sm"
							class="min-h-11 md:min-h-8"
							onclick={() => {
								pending = { id: connection.id, name: connection.name };
								confirmOpen = true;
							}}
						>
							{m.settings_disconnect()}
						</Button>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
	<ConnectedApplicationsSettings />
</div>

{#snippet step(number: number, title: string, body: Snippet | undefined)}
	<li class="flex gap-3">
		<span
			class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary"
			aria-hidden="true">{number}</span
		>
		<div class="min-w-0 flex-1 pt-0.5">
			<p class="text-sm font-medium">{title}</p>
			{#if body}{@render body()}{/if}
		</div>
	</li>
{/snippet}

{#snippet stepOpenBody()}
	<p class="mt-1 text-sm text-muted-foreground">{m.postmovo_integrations_web_step_open_body()}</p>
{/snippet}

{#snippet stepPasteBody()}
	{@render copyField(serverURL)}
{/snippet}

{#snippet stepCommandBody()}
	{@render copyField(command)}
{/snippet}

{#snippet copyField(value: string)}
	<div class="mt-2 flex items-center gap-2 rounded-lg border bg-muted/40 py-1 ps-3 pe-1">
		<code class="min-w-0 flex-1 py-1 font-mono text-sm break-all max-sm:text-xs">{value}</code>
		<Button
			variant="outline"
			size="sm"
			class="shrink-0"
			aria-label={m.common_copy()}
			onclick={() => void copy(value)}
		>
			<ThemeIcon role="copy" class="size-4" /><span class="max-sm:hidden">{m.common_copy()}</span>
		</Button>
	</div>
{/snippet}

{#snippet clientRow(name: string, body: string, href: string)}
	<div class="flex flex-wrap items-center gap-3 rounded-lg border px-4 py-3">
		<div class="min-w-0 flex-1">
			<p class="font-medium">{name}</p>
			<p class="text-sm text-muted-foreground">{body}</p>
		</div>
		<Button
			variant="outline"
			size="sm"
			class="min-h-11 md:min-h-8"
			{href}
			target="_blank"
			rel="noreferrer"
		>
			{m.postmovo_integrations_setup_guide()}
			<ThemeIcon role="external-link" class="size-4" />
		</Button>
	</div>
{/snippet}

<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={m.postmovo_integrations_disconnect_title({ name: pending?.name ?? '' })}
	description={m.postmovo_integrations_disconnect_body()}
	confirmLabel={m.settings_disconnect()}
	onConfirm={disconnect}
/>
