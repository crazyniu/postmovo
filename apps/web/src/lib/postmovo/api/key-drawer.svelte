<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
	// Makes an API key and shows it once: only now does the server give it out.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import { Switch } from '@openpost/ui/components/switch';
	import AppSelect from '#lib/components/app-select.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		apiTokenExpiryRequest,
		type APITokenExpiryPreset,
		type APITokenSummary
	} from '#lib/settings/settings-data.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import IconTile from '../kit/icon-tile.svelte';
	import { createAPIKey } from './api-access.ts';
	import { keyScopes } from './scopes.ts';

	let {
		open = $bindable(false),
		workspaceId,
		like,
		onreplace
	}: {
		open?: boolean;
		workspaceId: string;
		/** A key whose name and rights the new one starts with; its expiry is chosen anew. */
		like?: APITokenSummary;
		/** Asks whether the key it was made after should end now. */
		onreplace?: (old: APITokenSummary) => void;
	} = $props();

	const uid = $props.id();
	const expiries = [
		{ value: '30', label: m.settings_token_expiry_30_days },
		{ value: '90', label: m.settings_token_expiry_90_days },
		{ value: '365', label: m.settings_token_expiry_one_year },
		{ value: 'never', label: m.settings_never }
	] satisfies { value: APITokenExpiryPreset; label: () => string }[];

	let name = $state('');
	let scope = $state<string>('api:write');
	let everywhere = $state(false);
	let expiry = $state<string>('90');
	let busy = $state(false);
	let failure = $state('');
	let created = $state('');

	$effect(() => {
		if (!open) return;
		untrack(() => {
			name = like?.name ?? '';
			scope = like?.scope ?? 'api:write';
			everywhere = Boolean(like && !like.workspace_id);
			expiry = '90';
			failure = '';
			created = '';
		});
	});

	const expiryRequest = $derived(
		apiTokenExpiryRequest(expiries.find((option) => option.value === expiry)?.value ?? '90', '')
	);
	const date = (value: string) =>
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }).format(new Date(value));
	const expiryLine = $derived(
		expiryRequest && 'expires_at' in expiryRequest && expiryRequest.expires_at
			? m.postmovo_api_key_expires({ date: date(expiryRequest.expires_at) })
			: m.settings_token_expiry_never_description()
	);

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const chosen = keyScopes.find((option) => option.value === scope);
		if (busy || !chosen || !expiryRequest) return;
		busy = true;
		failure = '';
		try {
			created = await createAPIKey({
				name: name.trim() || m.postmovo_api_key_name_placeholder(),
				scope: chosen.value,
				workspaceId: everywhere ? '' : like?.workspace_id || workspaceId,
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
</script>

{#snippet picture()}<IconTile icon="key" />{/snippet}

<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid="api-key-drawer">
		{#if created}
			<Drawer.Header
				title={m.postmovo_api_key_ready()}
				description={m.postmovo_api_key_ready_body()}
				{picture}
			/>
			<Drawer.Body>
				<CopyLine value={created} label={m.postmovo_api_key_new()} testId="api-key-value" />
				{#if like && onreplace && like.status === 'active'}
					{@const old = like}
					<InlineNotice tone="info" message={m.postmovo_api_revoke_old({ name: old.name })}>
						{#snippet actions()}
							<Button variant="outline" onclick={() => onreplace(old)}
								>{m.postmovo_api_revoke_old_action()}</Button
							>
						{/snippet}
					</InlineNotice>
				{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button onclick={() => (open = false)}>{m.common_done()}</Button>
			</Drawer.Footer>
		{:else}
			<Drawer.Header title={m.postmovo_api_key_new()} {picture} />
			<form class="contents" onsubmit={create}>
				<Drawer.Body>
					<div class="grid gap-1.5">
						<Label for={`${uid}-name`}>
							{m.postmovo_api_key_name()}
							<span class="font-normal text-muted-foreground">({m.common_optional()})</span>
						</Label>
						<Input
							id={`${uid}-name`}
							bind:value={name}
							maxlength={80}
							placeholder={m.postmovo_api_key_name_placeholder()}
							autocomplete="off"
						/>
					</div>
					<Field.Set class="grid gap-1.5">
						<Field.Legend variant="label">{m.postmovo_api_permission()}</Field.Legend>
						<RadioGroup.Root
							value={scope}
							onValueChange={(next) => (scope = next)}
							data-slot="choice-list"
							class="gap-0"
						>
							{#each keyScopes as option (option.value)}
								<label data-slot="choice">
									<RadioGroup.Item value={option.value} aria-label={option.label()} />
									<span class="grid min-w-0">
										<span class="font-medium">{option.label()}</span>
										<span class="text-muted-foreground">{option.hint()}</span>
									</span>
								</label>
							{/each}
						</RadioGroup.Root>
					</Field.Set>
					<div data-slot="choice-list">
						<label data-slot="choice">
							<span class="min-w-0 flex-1">{m.postmovo_api_all_workspaces()}</span>
							<Switch bind:checked={everywhere} />
						</label>
					</div>
					<div class="grid gap-1.5">
						<Label for={`${uid}-expiry`}>{m.settings_token_expiry()}</Label>
						<AppSelect
							id={`${uid}-expiry`}
							value={expiry}
							options={expiries.map((option) => ({
								value: option.value,
								label: option.label()
							}))}
							ariaDescribedBy={`${uid}-expiry-line`}
							onValueChange={(next) => (expiry = next)}
						/>
						<p id={`${uid}-expiry-line`} class="text-muted-foreground">{expiryLine}</p>
					</div>
					{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				</Drawer.Body>
				<Drawer.Footer>
					<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" disabled={busy} data-testid="api-key-create"
						>{m.postmovo_home_create_key()}</Button
					>
				</Drawer.Footer>
			</form>
		{/if}
	</Drawer.Content>
</Drawer.Root>
