<script lang="ts">
	// PostMovo fork: the person's own API keys, after Buffer's Keys list. A key
	// is made in a dialog and shown once; the plan decides how many they keep.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import {
		apiTokenExpiryRequest,
		type APITokenExpiryPreset,
		type APITokenSummary
	} from '#lib/settings/settings-data.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createAPIKey, revokeAPIToken, type APIKeyScope } from './api-access.ts';
	import { hasRoom } from './api.ts';
	import CopyField from './copy-field.svelte';

	interface Props {
		keys: APITokenSummary[];
		/** Keys the plan allows; absent when there is no limit. */
		limit?: number;
	}
	let { keys, limit }: Props = $props();

	const dateFormat = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));
	const date = (value: string) => dateFormat.format(new Date(value));
	const working = $derived(keys.filter((key) => key.status === 'active').length);
	const room = $derived(hasRoom(working, limit));

	const scopes = [
		{
			value: 'api:write',
			label: m.settings_token_scope_api_write,
			hint: m.settings_token_scope_api_write_description
		},
		{
			value: 'api:read',
			label: m.settings_token_scope_api_read,
			hint: m.settings_token_scope_api_read_description
		},
		{
			value: 'cli:full',
			label: m.settings_token_scope_cli,
			hint: m.settings_token_scope_cli_description
		}
	] satisfies { value: APIKeyScope; label: () => string; hint: () => string }[];
	const scopeOf = (value: string) => scopes.find((scope) => scope.value === value);
	const expiries = [
		{ value: '30', label: m.settings_token_expiry_30_days },
		{ value: '90', label: m.settings_token_expiry_90_days },
		{ value: '365', label: m.settings_token_expiry_one_year },
		{ value: 'never', label: m.settings_never }
	] satisfies { value: APITokenExpiryPreset; label: () => string }[];

	function workspaceName(id: string | undefined): string {
		if (!id) return m.common_all_workspaces();
		return workspaceCtx.workspaces.find((workspace) => workspace.id === id)?.name ?? id;
	}

	let dialogOpen = $state(false);
	let name = $state('');
	let scope = $state<string>('api:write');
	let reach = $state('current');
	let expiry = $state<string>('90');
	let busy = $state(false);
	let failure = $state('');
	let created = $state('');

	function openDialog() {
		name = '';
		scope = 'api:write';
		reach = 'current';
		expiry = '90';
		failure = '';
		created = '';
		dialogOpen = true;
	}

	const expiryRequest = $derived(
		apiTokenExpiryRequest(expiries.find((option) => option.value === expiry)?.value ?? '90', '')
	);
	const expiryLine = $derived(
		expiryRequest && 'expires_at' in expiryRequest && expiryRequest.expires_at
			? m.postmovo_api_key_expires({ date: date(expiryRequest.expires_at) })
			: m.settings_token_expiry_never_description()
	);

	async function generate(event: SubmitEvent) {
		event.preventDefault();
		const chosen = scopeOf(scope);
		if (busy || !chosen || !expiryRequest) return;
		busy = true;
		failure = '';
		try {
			created = await createAPIKey({
				name: name.trim() || m.postmovo_api_key_name_placeholder(),
				scope: chosen.value,
				workspaceId: reach === 'current' ? (workspaceCtx.currentWorkspace?.id ?? '') : '',
				expiry:
					'expires_at' in expiryRequest && expiryRequest.expires_at
						? { expires_at: expiryRequest.expires_at }
						: { never_expires: true }
			});
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_api_key_failed());
		} finally {
			busy = false;
		}
	}

	let pending = $state<APITokenSummary | null>(null);
	let confirmOpen = $state(false);
	async function revoke(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		try {
			await revokeAPIToken(pending.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_api_revoke_failed()) };
		}
	}
</script>

<section aria-labelledby="api-keys" data-testid="api-keys">
	<div class="mb-3 flex flex-wrap items-center gap-x-3 gap-y-2">
		<div class="min-w-0 flex-1">
			<h2 id="api-keys" class="text-base font-semibold">{m.postmovo_api_keys()}</h2>
			{#if limit !== undefined}
				<p class="text-sm text-muted-foreground" data-testid="api-keys-count">
					{m.postmovo_api_keys_limit({ used: working, limit })}
				</p>
			{/if}
		</div>
		<Button
			variant="focal"
			class="[@media(pointer:coarse)]:min-h-11"
			disabled={!room}
			onclick={openDialog}
			data-testid="api-new-key"
		>
			<ThemeIcon role="add" class="size-4" aria-hidden="true" />
			{m.postmovo_api_new_key()}
		</Button>
	</div>

	{#if !room}
		<div
			class="mb-3 flex flex-wrap items-center gap-3 rounded-lg border bg-muted/30 p-3 text-sm"
			data-testid="api-keys-full"
		>
			<p class="min-w-0 flex-1 basis-56 text-muted-foreground">{m.postmovo_api_limit_reached()}</p>
			<Button
				variant="outline"
				size="sm"
				class="[@media(pointer:coarse)]:min-h-11"
				onclick={() => planDialog.show()}>{m.settings_instance_change_plan()}</Button
			>
		</div>
	{/if}

	{#if keys.length === 0}
		<p
			class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground"
			data-testid="api-keys-empty"
		>
			{m.postmovo_api_keys_empty()}
		</p>
	{:else}
		<ul class="flex flex-col gap-2">
			{#each keys as key (key.id)}
				<li
					class="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border p-4"
					data-testid="api-key"
				>
					<div class="min-w-0 flex-1 basis-64">
						<p class="flex flex-wrap items-center gap-2">
							<span class="font-medium">{key.name}</span>
							<code class="font-mono text-xs text-muted-foreground">{key.token_prefix}••••</code>
							{#if key.status === 'expired'}
								<span
									class="rounded-md bg-destructive/10 px-2 py-0.5 text-xs font-semibold text-destructive"
									>{m.settings_token_status_expired()}</span
								>
							{/if}
						</p>
						<p class="mt-1 text-sm text-muted-foreground">
							{m.settings_token_created({ date: date(key.created_at) })} ·
							{key.expires_at
								? m.postmovo_api_key_expires({ date: date(key.expires_at) })
								: m.postmovo_api_key_never_expires()}
						</p>
						<p class="mt-0.5 text-sm text-muted-foreground">
							{scopeOf(key.scope)?.label() ?? key.scope} · {workspaceName(key.workspace_id)} ·
							{key.last_used_at
								? m.settings_token_last_used({ date: date(key.last_used_at) })
								: m.settings_token_never_used()}
						</p>
					</div>
					<Button
						variant="outline"
						size="sm"
						class="[@media(pointer:coarse)]:min-h-11"
						onclick={() => {
							pending = key;
							confirmOpen = true;
						}}
						data-testid="api-key-revoke">{m.postmovo_api_revoke()}</Button
					>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<Dialog.Root bind:open={dialogOpen}>
	<Dialog.Content class="sm:max-w-lg" data-testid="api-key-dialog">
		{#if created}
			<Dialog.Header>
				<Dialog.Title>{m.postmovo_api_key_ready()}</Dialog.Title>
				<Dialog.Description>{m.postmovo_api_key_ready_body()}</Dialog.Description>
			</Dialog.Header>
			<CopyField value={created} label={m.postmovo_api_keys()} testid="api-key-value" />
			<Dialog.Footer>
				<Button variant="focal" onclick={() => (dialogOpen = false)}>{m.common_done()}</Button>
			</Dialog.Footer>
		{:else}
			<Dialog.Header>
				<Dialog.Title>{m.postmovo_api_key_dialog_title()}</Dialog.Title>
				<Dialog.Description>{m.postmovo_api_key_dialog_body()}</Dialog.Description>
			</Dialog.Header>
			<form class="grid gap-4" onsubmit={generate}>
				<div class="grid gap-1.5">
					<Label for="api-key-name">{m.postmovo_api_key_name()}</Label>
					<Input
						id="api-key-name"
						bind:value={name}
						maxlength={80}
						placeholder={m.postmovo_api_key_name_placeholder()}
						autocomplete="off"
					/>
				</div>
				<div class="grid gap-1.5">
					<Label for="api-key-expiry">{m.settings_token_expiry()}</Label>
					<AppSelect
						id="api-key-expiry"
						value={expiry}
						options={expiries.map((option) => ({ value: option.value, label: option.label() }))}
						onValueChange={(next) => (expiry = next)}
					/>
					<p class="text-sm text-muted-foreground">{expiryLine}</p>
				</div>
				<div class="grid gap-1.5">
					<Label for="api-key-scope">{m.settings_token_scope()}</Label>
					<AppSelect
						id="api-key-scope"
						value={scope}
						options={scopes.map((option) => ({ value: option.value, label: option.label() }))}
						onValueChange={(next) => (scope = next)}
					/>
					<p class="text-sm text-muted-foreground">{scopeOf(scope)?.hint()}</p>
				</div>
				<div class="grid gap-1.5">
					<Label for="api-key-reach">{m.common_workspace_access()}</Label>
					<AppSelect
						id="api-key-reach"
						value={reach}
						options={[
							{ value: 'current', label: m.postmovo_api_key_workspace_current() },
							{ value: 'all', label: m.postmovo_consent_all_workspaces() }
						]}
						onValueChange={(next) => (reach = next)}
					/>
				</div>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				<Dialog.Footer class="gap-2">
					<Button type="button" variant="outline" onclick={() => (dialogOpen = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" variant="focal" disabled={busy} data-testid="api-key-generate"
						>{m.postmovo_api_key_dialog_title()}</Button
					>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={m.postmovo_api_revoke_title({ name: pending?.name ?? '' })}
	description={m.postmovo_api_revoke_body()}
	confirmLabel={m.postmovo_api_revoke()}
	onConfirm={revoke}
/>
