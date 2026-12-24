<script lang="ts">
	// Passkeys: signing in with a fingerprint, a face or a security key.
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import { createPasskeyCredential } from '#lib/auth/webauthn.ts';
	import FormField from '#lib/components/form-field.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { showToast } from '#lib/toast.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import ConfirmDialog from './confirm-dialog.svelte';
	import { answered, type Security } from './security.svelte.ts';

	let { security }: { security: Security } = $props();

	const uid = $props.id();
	let addOpen = $state(false);
	let name = $state('');
	let removing = $state.raw<Security['passkeys'][number]>();
	let removeOpen = $state(false);

	function used(passkey: Security['passkeys'][number]): string {
		// The server writes year 1 for a passkey never used.
		return passkey.last_used_at && !passkey.last_used_at.startsWith('0001-')
			? m.settings_token_last_used({ date: formatActivityTime(passkey.last_used_at) })
			: m.settings_passkey_added_on({ date: formatActivityTime(passkey.created_at) });
	}

	async function add(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const permission = await security.permissionWithoutPassword('security.passkey.add', samePerson);
		if (permission === null) return false;
		const begun = answered(
			await client.POST('/auth/security/passkeys/begin', {
				body: { current_password: password, name, reauth_grant: permission || undefined }
			}),
			password
		);
		const credential = await createPasskeyCredential(begun.options);
		if (!samePerson()) return true;
		const status = answered(
			await client.POST('/auth/security/passkeys/finish', {
				body: { challenge_id: begun.challenge_id, name, credential }
			})
		);
		if (!samePerson()) return true;
		security.update(status);
		name = '';
		showToast(m.settings_passkey_added(), 'success');
		return true;
	}

	async function remove(password: string): Promise<boolean> {
		if (!removing) return true;
		const samePerson = security.begin();
		const permission = await security.permissionWithoutPassword(
			'security.passkey.remove',
			samePerson
		);
		if (permission === null) return false;
		const status = answered(
			await client.POST('/auth/security/passkeys/{passkey_id}/remove', {
				params: { path: { passkey_id: removing.id } },
				body: { current_password: password, reauth_grant: permission || undefined }
			}),
			password
		);
		if (!samePerson()) return true;
		security.update(status);
		showToast(m.settings_passkey_removed(), 'success');
		return true;
	}
</script>

<SettingSection
	title={m.settings_passkeys()}
	description={m.postmovo_settings_passkeys()}
	testId="passkeys"
>
	{#each security.passkeys as passkey (passkey.id)}
		<SettingRow label={passkey.name} description={used(passkey)}>
			{#snippet lead()}<ThemeIcon role="key" class="size-4 shrink-0" />{/snippet}
			<Button
				variant="outline"
				aria-label={`${m.common_remove()}: ${passkey.name}`}
				onclick={() => {
					removing = passkey;
					removeOpen = true;
				}}>{m.common_remove()}</Button
			>
		</SettingRow>
	{/each}
	<SettingRow
		label={security.passkeys.length
			? m.postmovo_settings_another_passkey()
			: m.settings_no_passkeys()}
	>
		<Button variant="outline" onclick={() => (addOpen = true)}>{m.settings_add_passkey()}</Button>
	</SettingRow>
</SettingSection>

<ConfirmDialog
	bind:open={addOpen}
	{security}
	title={m.settings_add_passkey()}
	confirmLabel={m.compose_ai_continue()}
	onconfirm={add}
>
	<FormField id={`${uid}-name`} label={m.media_sort_name()}>
		{#snippet children({ id, describedBy })}
			<Input
				{id}
				maxlength={100}
				placeholder={m.settings_passkey_name_placeholder()}
				aria-describedby={describedBy}
				bind:value={name}
			/>
		{/snippet}
	</FormField>
</ConfirmDialog>
<ConfirmDialog
	bind:open={removeOpen}
	{security}
	title={m.image_editor_public_delete_design({ title: removing?.name ?? '' })}
	description={m.postmovo_settings_passkey_remove()}
	confirmLabel={m.common_remove()}
	destructive
	onconfirm={remove}
/>
