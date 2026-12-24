<script lang="ts">
	// What the person can take with them, and closing the account.
	import { get } from 'svelte/store';
	import { Button } from '@openpost/ui/components/button';
	import { goto } from '$app/navigation';
	import { client, type AccountDeletionImpact } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DeleteAccountDialog from '#lib/components/delete-account-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import ConfirmDialog from './confirm-dialog.svelte';
	import { answered, type Security } from './security.svelte.ts';

	let { security }: { security: Security } = $props();

	const email = $derived(security.status?.user.email ?? $auth.user?.email ?? '');
	let exportOpen = $state(false);
	let deleteOpen = $state(false);
	let impact = $state.raw<AccountDeletionImpact>();
	let reviewing = $state(false);
	let failure = $state('');

	async function exportData(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const permission = await security.permissionWithoutPassword('account.export', samePerson);
		if (permission === null) return false;
		const data = answered(
			await client.POST('/auth/account/export', {
				body: { current_password: password, reauth_grant: permission || undefined }
			}),
			password
		);
		if (!samePerson()) return true;
		const url = URL.createObjectURL(
			new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
		);
		const anchor = document.createElement('a');
		anchor.href = url;
		anchor.download = `postmovo-account-export-${data.generated_at.slice(0, 10)}.json`;
		anchor.click();
		setTimeout(() => URL.revokeObjectURL(url), 0);
		showToast(m.settings_export_success(), 'success');
		return true;
	}

	async function review() {
		if (reviewing) return;
		const samePerson = security.begin();
		reviewing = true;
		failure = '';
		try {
			const answer = answered(await client.GET('/auth/account/deletion-impact'));
			if (!samePerson()) return;
			impact = answer;
			deleteOpen = true;
		} catch (cause) {
			failure = toUserMessage(cause, m.settings_action_failed());
		} finally {
			reviewing = false;
		}
	}

	async function deleted() {
		if (get(auth).user) await goto(resolveAppPath('/account-deleted'));
		workspaceCtx.reset();
	}
</script>

<SettingSection title={m.postmovo_settings_your_data()}>
	<SettingRow label={m.settings_export_data()} description={m.postmovo_settings_export()}>
		<Button variant="outline" onclick={() => (exportOpen = true)}>{m.common_download()}</Button>
	</SettingRow>
</SettingSection>

<SettingSection id="delete-account" title={m.settings_delete_account()} tone="danger">
	<SettingRow label={m.settings_delete_account()} description={m.settings_delete_account_body()}>
		<Button variant="destructive" disabled={reviewing} onclick={review}
			>{reviewing ? m.settings_delete_loading() : m.settings_delete_review()}</Button
		>
		{#snippet below()}
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		{/snippet}
	</SettingRow>
</SettingSection>

<ConfirmDialog
	bind:open={exportOpen}
	{security}
	title={m.settings_export_data()}
	confirmLabel={m.common_download()}
	onconfirm={exportData}
/>
{#if impact}
	<DeleteAccountDialog
		bind:open={deleteOpen}
		{email}
		{impact}
		hasPassword={security.hasPassword}
		reauthProviderID={security.providerID}
		hasPasskey={security.passkeys.length > 0}
		onDeleted={deleted}
	/>
{/if}
