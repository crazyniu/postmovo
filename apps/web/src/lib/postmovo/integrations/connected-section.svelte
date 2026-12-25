<script lang="ts">
	// What reaches PostMovo in the person's name: AI assistants and other apps.
	import { createQuery } from '@tanstack/svelte-query';
	import {
		apiTokensQueryOptions,
		developerQueryKeys,
		externalApplicationQueryKeys,
		externalInstallationsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryClient } from '#lib/query/client.ts';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { externalApplicationQueryAPI } from '#lib/query/external-applications.ts';
	import type { APITokenSummary } from '#lib/settings/settings-data.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { integrationTokens } from '../api/api.ts';
	import AgentMark from '../home/agent-mark.svelte';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { canWrite } from './connections.ts';

	type Installation = components['schemas']['ExternalInstallationResponse'];

	const tokens = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const installations = createQuery(() =>
		externalInstallationsQueryOptions(externalApplicationQueryAPI)
	);
	const assistants = $derived(integrationTokens(tokens.data ?? []));
	const apps = $derived(
		(installations.data ?? []).filter((installation) => installation.status === 'active')
	);
	const failed = $derived(tokens.error ?? installations.error);
	const none = $derived(
		tokens.isSuccess && installations.isSuccess && !assistants.length && !apps.length
	);

	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));
	function assistantLine(token: APITokenSummary): string {
		return m.postmovo_integrations_connection_meta({
			date: day.format(new Date(token.created_at)),
			access: canWrite(token)
				? m.postmovo_integrations_access_full()
				: m.postmovo_integrations_access_read()
		});
	}
	const marks = ['claude', 'chatgpt', 'grok', 'perplexity', 'cursor', 'openclaw'];
	const markOf = (name: string) => marks.find((mark) => name.toLowerCase().startsWith(mark));
	const workspaceName = (id: string) =>
		workspaceCtx.workspaces.find((workspace) => workspace.id === id)?.name ?? id;

	type Ending =
		| { kind: 'assistant'; id: string; name: string }
		| { kind: 'app'; id: string; name: string }
		| { kind: 'workspace'; id: string; name: string; workspaceId: string };
	let ending = $state.raw<Ending>();
	let confirmOpen = $state(false);
	function ask(next: Ending) {
		ending = next;
		confirmOpen = true;
	}

	function request(end: Ending) {
		switch (end.kind) {
			case 'assistant':
				return client.DELETE('/api-tokens/{id}', { params: { path: { id: end.id } } });
			case 'app':
				return client.DELETE('/external-applications/installations/{id}', {
					params: { path: { id: end.id } }
				});
			case 'workspace':
				return client.DELETE(
					'/external-applications/installations/{id}/workspaces/{workspace_id}',
					{ params: { path: { id: end.id, workspace_id: end.workspaceId } } }
				);
		}
	}
	async function disconnect(): Promise<DestructiveActionOutcome> {
		if (!ending) return { ok: false };
		try {
			const result = await request(ending);
			if (result.error !== undefined) throw apiProblem(result);
			await queryClient.invalidateQueries({
				queryKey:
					ending.kind === 'assistant'
						? developerQueryKeys.apiTokens()
						: externalApplicationQueryKeys.installations()
			});
			return { ok: true, successMessage: m.postmovo_integrations_disconnected() };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.settings_action_failed()) };
		}
	}
</script>

{#snippet workspacesOf(app: Installation)}
	<ul class="grid gap-2">
		{#each app.workspace_ids ?? [] as workspaceId (workspaceId)}
			<li class="flex items-center justify-between gap-3">
				<span class="truncate">{workspaceName(workspaceId)}</span>
				<Button
					variant="outline"
					aria-label={`${m.common_remove()}: ${workspaceName(workspaceId)}`}
					onclick={() =>
						ask({ kind: 'workspace', id: app.id, name: app.application_name, workspaceId })}
					>{m.common_remove()}</Button
				>
			</li>
		{/each}
	</ul>
{/snippet}

<SettingSection
	title={m.postmovo_integrations_active()}
	description={m.postmovo_settings_connected()}
	testId="connected-apps"
>
	{#if failed}
		<SettingRow label={toUserMessage(failed, m.settings_action_failed())}>
			<Button
				variant="outline"
				onclick={() => {
					void tokens.refetch();
					void installations.refetch();
				}}>{m.common_retry()}</Button
			>
		</SettingRow>
	{:else if none}
		<SettingRow label={m.postmovo_settings_connected_none()} />
	{/if}
	{#each assistants as token (token.id)}
		<SettingRow label={token.name} description={assistantLine(token)} testId="ai-connection">
			{#snippet lead()}
				{@const mark = markOf(token.name)}
				{#if mark}<AgentMark agent={mark} class="size-5" />
				{:else}<ThemeIcon role="sparkles" class="size-5" />{/if}
			{/snippet}
			<Button
				variant="outline"
				aria-label={`${m.settings_disconnect()}: ${token.name}`}
				onclick={() => ask({ kind: 'assistant', id: token.id, name: token.name })}
				>{m.settings_disconnect()}</Button
			>
		</SettingRow>
	{/each}
	{#each apps as app (app.id)}
		<SettingRow
			label={app.application_name}
			description={app.scopes.split(/\s+/).filter(Boolean).join(', ')}
			testId="connected-app"
		>
			{#snippet lead()}<ThemeIcon role="layout" class="size-5" />{/snippet}
			<Button
				variant="outline"
				aria-label={`${m.settings_disconnect()}: ${app.application_name}`}
				onclick={() => ask({ kind: 'app', id: app.id, name: app.application_name })}
				>{m.settings_disconnect()}</Button
			>
			{#snippet below()}{@render workspacesOf(app)}{/snippet}
		</SettingRow>
	{/each}
</SettingSection>

<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={ending?.kind === 'workspace'
		? m.settings_remove_connected_workspace()
		: m.postmovo_integrations_disconnect_title({ name: ending?.name ?? '' })}
	description={ending?.kind === 'workspace'
		? m.settings_remove_connected_workspace_body()
		: ending?.kind === 'app'
			? m.settings_disconnect_app_body()
			: m.postmovo_integrations_disconnect_body()}
	confirmLabel={ending?.kind === 'workspace' ? m.common_remove() : m.settings_disconnect()}
	onConfirm={disconnect}
/>
