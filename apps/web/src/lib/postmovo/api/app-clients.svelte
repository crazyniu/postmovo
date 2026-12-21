<script lang="ts">
	// PostMovo fork: app clients, after Buffer's App Clients tab — OAuth clients
	// a developer registers so other people can connect their PostMovo accounts
	// to the developer's app. The plan decides how many a person keeps.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageLoading from '#lib/components/page-loading.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import {
		appClientsQueryOptions,
		createAppClient,
		deleteAppClient,
		rotateAppClientSecret,
		type AppClient
	} from './api-access.ts';
	import { hasRoom, redirectList } from './api.ts';
	import CopyField from './copy-field.svelte';

	interface Props {
		/** App clients the plan allows; absent when there is no limit. */
		limit?: number;
	}
	let { limit }: Props = $props();

	const query = createQuery(() => appClientsQueryOptions());
	const clients = $derived(query.data?.clients ?? []);
	const scopeChoices = $derived(query.data?.scopes ?? []);
	const loadError = $derived(
		query.error ? toUserMessage(query.error, m.postmovo_api_clients_failed()) : ''
	);
	const room = $derived(hasRoom(clients.length, limit));
	const dateFormat = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));

	const types = [
		{ value: 'confidential', label: m.postmovo_api_client_confidential },
		{ value: 'public', label: m.postmovo_api_client_public }
	] satisfies { value: AppClient['client_type']; label: () => string }[];

	let dialogOpen = $state(false);
	let name = $state('');
	let clientType = $state<string>('confidential');
	let redirects = $state('');
	let chosenScopes = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	// What the dialog shows after a client is made or its secret replaced.
	let issued = $state<{ title: string; clientId: string; secret: string } | null>(null);

	function openDialog() {
		name = '';
		clientType = 'confidential';
		redirects = '';
		chosenScopes = [...scopeChoices];
		failure = '';
		issued = null;
		dialogOpen = true;
	}

	function toggleScope(scope: string, on: boolean) {
		chosenScopes = on
			? [...chosenScopes.filter((held) => held !== scope), scope]
			: chosenScopes.filter((held) => held !== scope);
	}

	const urls = $derived(redirectList(redirects));
	const ready = $derived(Boolean(name.trim()) && urls.length > 0 && chosenScopes.length > 0);

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const type = types.find((option) => option.value === clientType);
		if (busy || !ready || !type) return;
		busy = true;
		failure = '';
		try {
			const result = await createAppClient({
				name: name.trim(),
				clientType: type.value,
				redirectUris: urls,
				scopes: chosenScopes
			});
			issued = {
				title: m.postmovo_api_client_created(),
				clientId: result.client.client_id,
				secret: result.secret
			};
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_api_client_failed());
		} finally {
			busy = false;
		}
	}

	let pending = $state<{ client: AppClient; action: 'delete' | 'rotate' } | null>(null);
	let confirmOpen = $state(false);
	function ask(client: AppClient, action: 'delete' | 'rotate') {
		pending = { client, action };
		confirmOpen = true;
	}

	async function confirm(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		const { client, action } = pending;
		try {
			if (action === 'delete') {
				await deleteAppClient(client.id);
			} else {
				const secret = await rotateAppClientSecret(client.id);
				issued = {
					title: m.postmovo_api_client_new_secret(),
					clientId: client.client_id,
					secret
				};
				dialogOpen = true;
			}
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_api_client_action_failed()) };
		}
	}
</script>

<section aria-labelledby="api-clients" data-testid="api-clients">
	<div class="mb-3 flex flex-wrap items-center gap-x-3 gap-y-2">
		<div class="min-w-0 flex-1 basis-64">
			<h2 id="api-clients" class="text-base font-semibold">{m.postmovo_api_tab_clients()}</h2>
			<p class="text-sm text-muted-foreground">
				{m.postmovo_api_clients_body()}
				{#if limit !== undefined && query.isSuccess}
					<span class="block" data-testid="api-clients-count"
						>{m.postmovo_api_keys_limit({ used: clients.length, limit })}</span
					>
				{/if}
			</p>
		</div>
		{#if clients.length > 0}
			<Button
				variant="focal"
				class="[@media(pointer:coarse)]:min-h-11"
				disabled={!room}
				onclick={openDialog}
				data-testid="api-new-client"
			>
				<ThemeIcon role="add" class="size-4" aria-hidden="true" />
				{m.postmovo_api_new_client()}
			</Button>
		{/if}
	</div>

	{#if loadError}
		<InlineNotice tone="error" message={loadError}>
			{#snippet actions()}
				<Button variant="outline" size="sm" onclick={() => query.refetch()}
					>{m.common_retry()}</Button
				>
			{/snippet}
		</InlineNotice>
	{:else if query.isPending}
		<PageLoading layout="list" label={m.common_loading()} items={2} />
	{:else}
		{#if !room}
			<div
				class="mb-3 flex flex-wrap items-center gap-3 rounded-lg border bg-muted/30 p-3 text-sm"
				data-testid="api-clients-full"
			>
				<p class="min-w-0 flex-1 basis-56 text-muted-foreground">
					{m.postmovo_api_limit_reached()}
				</p>
				<Button
					variant="outline"
					size="sm"
					class="[@media(pointer:coarse)]:min-h-11"
					onclick={() => planDialog.show()}>{m.settings_instance_change_plan()}</Button
				>
			</div>
		{/if}
		{#if clients.length === 0}
			<div
				class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-10 text-center"
				data-testid="api-clients-empty"
			>
				<span
					class="flex size-11 items-center justify-center rounded-full bg-primary/10 text-primary"
					aria-hidden="true"><ThemeIcon role="plugin" class="size-5" /></span
				>
				<h3 class="font-semibold">{m.postmovo_api_clients_empty_title()}</h3>
				<Button
					variant="focal"
					class="[@media(pointer:coarse)]:min-h-11"
					disabled={!room}
					onclick={openDialog}
					data-testid="api-new-client">{m.postmovo_api_new_client()}</Button
				>
			</div>
		{:else}
			<ul class="flex flex-col gap-2">
				{#each clients as client (client.id)}
					<li class="rounded-xl border p-4" data-testid="api-client">
						<div class="flex flex-wrap items-start gap-x-4 gap-y-2">
							<div class="min-w-0 flex-1 basis-64">
								<p class="font-medium">{client.name}</p>
								<p class="mt-0.5 text-sm text-muted-foreground">
									{m.postmovo_api_client_summary({
										type:
											client.client_type === 'public'
												? m.preview_public()
												: m.postmovo_api_client_type_confidential(),
										count: client.allowed_scopes?.length ?? 0
									})} ·
									{m.settings_token_created({
										date: dateFormat.format(new Date(client.created_at))
									})}
								</p>
							</div>
							<div class="flex flex-wrap gap-2">
								{#if client.client_type === 'confidential'}
									<Button
										variant="outline"
										size="sm"
										class="[@media(pointer:coarse)]:min-h-11"
										onclick={() => ask(client, 'rotate')}
										data-testid="api-client-rotate">{m.workflows_rotate_secret()}</Button
									>
								{/if}
								<Button
									variant="outline"
									size="sm"
									class="[@media(pointer:coarse)]:min-h-11"
									onclick={() => ask(client, 'delete')}
									data-testid="api-client-delete">{m.common_delete()}</Button
								>
							</div>
						</div>
						<div class="mt-3 grid gap-1.5">
							<p class="text-xs font-medium text-muted-foreground">{m.settings_sso_client_id()}</p>
							<CopyField value={client.client_id} label={m.settings_sso_client_id()} />
						</div>
						<div class="mt-3 grid gap-1">
							<p class="text-xs font-medium text-muted-foreground">
								{m.settings_external_app_redirects()}
							</p>
							{#each client.redirect_uris ?? [] as uri (uri)}
								<p class="font-mono text-xs break-all">{uri}</p>
							{/each}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>

<Dialog.Root bind:open={dialogOpen}>
	<Dialog.Content
		class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg"
		data-testid="api-client-dialog"
	>
		{#if issued}
			<Dialog.Header>
				<Dialog.Title>{issued.title}</Dialog.Title>
				{#if issued.secret}
					<Dialog.Description>{m.postmovo_api_client_secret_note()}</Dialog.Description>
				{/if}
			</Dialog.Header>
			<div class="grid gap-3">
				<div class="grid gap-1.5">
					<p class="text-sm font-medium">{m.settings_sso_client_id()}</p>
					<CopyField
						value={issued.clientId}
						label={m.settings_sso_client_id()}
						testid="api-client-id"
					/>
				</div>
				{#if issued.secret}
					<div class="grid gap-1.5">
						<p class="text-sm font-medium">{m.settings_sso_client_secret()}</p>
						<CopyField
							value={issued.secret}
							label={m.settings_sso_client_secret()}
							testid="api-client-secret"
						/>
					</div>
				{/if}
			</div>
			<Dialog.Footer>
				<Button variant="focal" onclick={() => (dialogOpen = false)}>{m.common_done()}</Button>
			</Dialog.Footer>
		{:else}
			<Dialog.Header>
				<Dialog.Title>{m.postmovo_api_client_dialog_title()}</Dialog.Title>
			</Dialog.Header>
			<form class="grid gap-4" onsubmit={create}>
				<div class="grid gap-1.5">
					<Label for="api-client-name">{m.settings_configuration_app_name()}</Label>
					<Input id="api-client-name" bind:value={name} maxlength={80} required />
				</div>
				<fieldset class="grid gap-2">
					<legend class="mb-1.5 text-sm font-medium">{m.settings_external_app_type()}</legend>
					<RadioGroup.Root
						value={clientType}
						class="grid gap-2"
						onValueChange={(next) => (clientType = next)}
					>
						{#each types as option (option.value)}
							<label
								class={[
									'flex min-h-11 cursor-pointer items-center gap-3 rounded-lg border px-3 py-2 text-sm has-focus-visible:ring-2 has-focus-visible:ring-ring',
									clientType === option.value ? 'border-primary bg-primary/5' : 'border-border'
								]}
							>
								<RadioGroup.Item value={option.value} aria-label={option.label()} />
								<span>{option.label()}</span>
							</label>
						{/each}
					</RadioGroup.Root>
				</fieldset>
				<div class="grid gap-1.5">
					<Label for="api-client-redirects">{m.settings_external_app_redirects()}</Label>
					<Textarea
						id="api-client-redirects"
						bind:value={redirects}
						rows={3}
						placeholder="https://example.com/oauth/callback"
						class="font-mono"
						required
					/>
					<p class="text-sm text-muted-foreground">{m.postmovo_api_client_redirects_hint()}</p>
				</div>
				<fieldset class="grid gap-2">
					<legend class="mb-1.5 text-sm font-medium">{m.postmovo_api_client_scopes()}</legend>
					{#each scopeChoices as scope (scope)}
						<label class="flex min-h-8 items-center gap-2.5 text-sm">
							<Checkbox
								checked={chosenScopes.includes(scope)}
								onCheckedChange={(on) => toggleScope(scope, on === true)}
							/>
							<code class="font-mono text-xs">{scope}</code>
						</label>
					{/each}
				</fieldset>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				<Dialog.Footer class="gap-2">
					<Button type="button" variant="ghost" onclick={() => (dialogOpen = false)}
						>{m.common_cancel()}</Button
					>
					<Button
						type="submit"
						variant="focal"
						disabled={busy || !ready}
						data-testid="api-client-create">{m.postmovo_api_client_create()}</Button
					>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={pending?.action === 'rotate'
		? m.postmovo_api_client_rotate_title({ name: pending.client.name })
		: m.postmovo_tags_delete_title({ name: pending?.client.name ?? '' })}
	description={pending?.action === 'rotate'
		? m.postmovo_api_client_rotate_body()
		: m.postmovo_api_client_delete_body()}
	confirmLabel={pending?.action === 'rotate' ? m.workflows_rotate_secret() : m.common_delete()}
	onConfirm={confirm}
/>
