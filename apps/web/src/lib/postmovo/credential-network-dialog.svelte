<script lang="ts">
	import { untrack } from 'svelte';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import {
		providerDescription,
		providerTitle,
		type ProviderEntry
	} from '#lib/components/account-presentation.ts';
	import CredentialConnectDialog from '#lib/components/credential-connect-dialog.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';

	/** Connects a network whose accounts are typed keys, from the fields the server lists for it. */
	let {
		workspaceID,
		provider,
		title = m.postmovo_connect_network({ network: providerTitle(provider) }),
		siteURL = '',
		isCurrent,
		onClose,
		onConnected
	}: {
		workspaceID: string;
		provider: ProviderEntry;
		title?: string;
		/** The site of an account that signs in again. */
		siteURL?: string;
		isCurrent: () => boolean;
		onClose: () => void;
		onConnected: (connection: components['schemas']['AccountConnectionResponse']) => Promise<void>;
	} = $props();

	const labels = new Map<string, () => string>([
		['site_url', () => m.postmovo_connect_field_site()],
		['username', () => m.common_username()],
		['application_password', () => m.postmovo_connect_field_application_password()],
		['api_key', () => m.postmovo_connect_field_api_key()],
		['api_token', () => m.postmovo_connect_field_access_token()],
		['access_token', () => m.postmovo_connect_field_access_token()],
		['private_key', () => m.postmovo_connect_field_private_key()]
	]);
	const placeholders = new Map([
		['site_url', 'https://example.com'],
		['private_key', 'nsec1…']
	]);

	const declared = untrack(() => provider.credential_fields ?? []);
	const values = $state<Record<string, string>>(
		Object.fromEntries(
			declared.map((field) => [field.key, field.key === 'site_url' ? untrack(() => siteURL) : ''])
		)
	);
	let loading = $state(false);
	let error = $state('');

	const fields = declared.map((field) => ({
		id: `credential-${field.key}`,
		label: labels.get(field.key)?.() ?? field.key,
		kind: field.kind === 'password' ? ('password' as const) : ('text' as const),
		placeholder: placeholders.get(field.key),
		get value() {
			return values[field.key] ?? '';
		},
		set value(next: string) {
			values[field.key] = next;
		}
	}));

	async function connect() {
		if (loading || !isCurrent()) return;
		loading = true;
		error = '';
		try {
			const result = await client.POST('/accounts/credentials', {
				body: { workspace_id: workspaceID, platform: provider.platform, values: { ...values } },
				cache: 'no-store'
			});
			if (!result.data) throw apiProblem(result);
			for (const field of declared) values[field.key] = '';
			await onConnected(result.data);
		} catch (cause) {
			error = toUserMessage(cause, m.accounts_connect_failed());
		} finally {
			loading = false;
		}
	}
</script>

<CredentialConnectDialog
	bind:open={
		() => true,
		(value) => {
			if (!value && !loading) onClose();
		}
	}
	{title}
	description={providerDescription(provider)}
	{fields}
	{loading}
	{error}
	onSubmit={connect}
	onErrorDismiss={() => (error = '')}
/>
