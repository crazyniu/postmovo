<script lang="ts" module>
	/** A client's ID and secret, shown once after it is made or replaced. */
	export interface IssuedClient {
		title: string;
		clientId: string;
		/** Empty for a public client, which has none. */
		secret: string;
	}
</script>

<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
	// One app client: a form while it is made, then its secret, later its details.
	import { untrack } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Panel } from '@openpost/ui/components/panel';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import { Textarea } from '@openpost/ui/components/textarea';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ActionButtons from '../kit/action-buttons.svelte';
	import type { MoreAction } from '../kit/actions.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import IconTile from '../kit/icon-tile.svelte';
	import { createAppClient, type AppClient } from './api-access.ts';
	import { redirectList } from './api.ts';

	let {
		open = $bindable(false),
		client,
		issued = $bindable(),
		scopes,
		actions
	}: {
		open?: boolean;
		/** The client to look at; a new one without it. */
		client?: AppClient;
		issued?: IssuedClient;
		/** The permissions a client can ask for. */
		scopes: readonly string[];
		actions: readonly MoreAction[];
	} = $props();

	const uid = $props.id();
	const types = [
		{ value: 'confidential', label: m.postmovo_api_client_confidential },
		{ value: 'public', label: m.postmovo_api_client_public }
	] satisfies { value: AppClient['client_type']; label: () => string }[];

	let name = $state('');
	let clientType = $state<string>('confidential');
	let redirects = $state('');
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	$effect(() => {
		if (!open || client) return;
		untrack(() => {
			name = '';
			clientType = 'confidential';
			redirects = '';
			chosen = [...scopes];
			failure = '';
		});
	});

	const urls = $derived(redirectList(redirects));
	const ready = $derived(Boolean(name.trim()) && urls.length > 0 && chosen.length > 0);
	function choose(scope: string, on: boolean) {
		chosen = scopes.filter((held) => (held === scope ? on : chosen.includes(held)));
	}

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
				scopes: chosen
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
</script>

{#snippet picture()}<IconTile icon="plugin" />{/snippet}
{#snippet buttons()}<ActionButtons {actions} />{/snippet}

<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid="api-client-drawer">
		{#if issued}
			<Drawer.Header
				title={issued.title}
				description={issued.secret ? m.postmovo_api_client_secret_note() : ''}
				{picture}
			/>
			<Drawer.Body>
				<Panel title={m.settings_sso_client_id()}>
					<CopyLine
						value={issued.clientId}
						label={m.settings_sso_client_id()}
						testId="api-client-id"
					/>
				</Panel>
				{#if issued.secret}
					<Panel title={m.settings_sso_client_secret()}>
						<CopyLine
							value={issued.secret}
							label={m.settings_sso_client_secret()}
							testId="api-client-secret"
						/>
					</Panel>
				{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button onclick={() => (open = false)}>{m.common_done()}</Button>
			</Drawer.Footer>
		{:else if client}
			<Drawer.Header
				title={client.name}
				description={types.find((option) => option.value === client.client_type)?.label() ?? ''}
				{picture}
				actions={buttons}
			/>
			<Drawer.Body>
				<Panel title={m.settings_sso_client_id()}>
					<CopyLine value={client.client_id} label={m.settings_sso_client_id()} />
				</Panel>
				<Panel title={m.settings_external_app_redirects()}>
					<ul class="grid gap-1">
						{#each client.redirect_uris ?? [] as uri (uri)}
							<li class="font-mono break-all"><bdi>{uri}</bdi></li>
						{/each}
					</ul>
				</Panel>
				<Panel title={m.postmovo_connections_permissions()}>
					<ul class="flex flex-wrap gap-2">
						{#each client.allowed_scopes ?? [] as scope (scope)}
							<li class="max-w-full">
								<Badge variant="secondary" class="break-all">{scope}</Badge>
							</li>
						{/each}
					</ul>
				</Panel>
			</Drawer.Body>
		{:else}
			<Drawer.Header title={m.postmovo_api_client_dialog_title()} {picture} />
			<form class="contents" onsubmit={create}>
				<Drawer.Body>
					<div class="grid gap-1.5">
						<Label for={`${uid}-name`}>{m.settings_configuration_app_name()}</Label>
						<Input id={`${uid}-name`} bind:value={name} maxlength={80} required />
					</div>
					<Field.Set class="grid gap-1.5">
						<Field.Legend variant="label">{m.settings_external_app_type()}</Field.Legend>
						<RadioGroup.Root
							value={clientType}
							onValueChange={(next) => (clientType = next)}
							data-slot="choice-list"
							class="gap-0"
						>
							{#each types as option (option.value)}
								<label data-slot="choice">
									<RadioGroup.Item value={option.value} aria-label={option.label()} />
									<span class="min-w-0">{option.label()}</span>
								</label>
							{/each}
						</RadioGroup.Root>
					</Field.Set>
					<div class="grid gap-1.5">
						<Label for={`${uid}-redirects`}>{m.settings_external_app_redirects()}</Label>
						<Textarea
							id={`${uid}-redirects`}
							bind:value={redirects}
							rows={3}
							placeholder="https://example.com/oauth/callback"
							class="font-mono"
							aria-describedby={`${uid}-redirects-hint`}
							required
						/>
						<p id={`${uid}-redirects-hint`} class="text-muted-foreground">
							{m.postmovo_api_client_redirects_hint()}
						</p>
					</div>
					<Field.Set class="grid gap-1.5">
						<Field.Legend variant="label">{m.postmovo_api_client_scopes()}</Field.Legend>
						<div class="grid grid-cols-2 gap-2">
							{#each scopes as scope (scope)}
								<label class="flex min-w-0 items-center gap-2">
									<Checkbox
										checked={chosen.includes(scope)}
										onCheckedChange={(on) => choose(scope, on === true)}
									/>
									<span class="min-w-0 font-mono break-words">{scope}</span>
								</label>
							{/each}
						</div>
					</Field.Set>
					{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				</Drawer.Body>
				<Drawer.Footer>
					<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" disabled={busy || !ready} data-testid="api-client-create"
						>{m.postmovo_api_client_create()}</Button
					>
				</Drawer.Footer>
			</form>
		{/if}
	</Drawer.Content>
</Drawer.Root>
