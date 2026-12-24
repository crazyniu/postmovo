<script lang="ts">
	// Two-step sign-in: an authenticator app and its recovery codes.
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { client } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import AuthenticatorDialog, {
		type AuthenticatorSetup,
		type RecoverySet
	} from './authenticator-dialog.svelte';
	import ConfirmDialog from './confirm-dialog.svelte';
	import { answered, type SamePerson, type Security } from './security.svelte.ts';

	let { security }: { security: Security } = $props();

	const on = $derived(security.status?.totp_enabled === true);
	let setup = $state.raw<AuthenticatorSetup>();
	let recovery = $state.raw<RecoverySet>();
	let remaining = $state<number>();

	let setupOpen = $state(false);
	let checkOpen = $state(false);
	let replaceOpen = $state(false);
	let turnOffOpen = $state(false);

	// Each of these takes the password itself, or a permission without one.
	async function proven(action: string, password: string, samePerson: SamePerson) {
		const permission = await security.permissionWithoutPassword(action, samePerson);
		return permission === null
			? null
			: { current_password: password, reauth_grant: permission || undefined };
	}

	async function start(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const body = await proven('security.totp.setup', password, samePerson);
		if (!body) return false;
		const answer = answered(await client.POST('/auth/security/totp/setup', { body }), password);
		if (samePerson()) setup = answer;
		return true;
	}

	async function check(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const body = await proven('security.totp.recovery.inspect', password, samePerson);
		if (!body) return false;
		const answer = answered(
			await client.POST('/auth/security/totp/recovery-codes/status', { body }),
			password
		);
		if (samePerson()) remaining = answer.remaining;
		return true;
	}

	async function replace(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const body = await proven('security.totp.recovery.regenerate', password, samePerson);
		if (!body) return false;
		const answer = answered(
			await client.POST('/auth/security/totp/recovery-codes/regenerate', { body }),
			password
		);
		if (samePerson())
			recovery = {
				for: 'replace',
				challenge_id: answer.challenge_id,
				codes: answer.recovery_codes ?? []
			};
		return true;
	}

	async function turnOff(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const body = await proven('security.totp.disable', password, samePerson);
		if (!body) return false;
		const status = answered(await client.POST('/auth/security/totp/disable', { body }), password);
		if (!samePerson()) return true;
		security.update(status);
		remaining = undefined;
		showToast(m.settings_authenticator_disabled_notice(), 'success');
		return true;
	}
</script>

<SettingSection
	title={m.settings_security_two_step()}
	description={m.postmovo_settings_two_step()}
	testId="two-step"
>
	{#snippet badge()}
		<Badge tone={on ? 'success' : 'neutral'}
			>{on ? m.settings_configuration_enabled() : m.settings_configuration_disabled()}</Badge
		>
	{/snippet}
	<SettingRow label={m.settings_authenticator()}>
		{#if on}
			<Button variant="outline" class="text-destructive" onclick={() => (turnOffOpen = true)}
				>{m.postmovo_settings_turn_off()}</Button
			>
		{:else}
			<Button variant="focal" onclick={() => (setupOpen = true)}
				>{m.postmovo_settings_set_up()}</Button
			>
		{/if}
	</SettingRow>
	{#if on}
		<SettingRow
			label={m.postmovo_settings_recovery_codes()}
			description={remaining === undefined
				? m.postmovo_settings_recovery_codes_hint()
				: remaining === 1
					? m.settings_recovery_codes_remaining_one()
					: m.settings_recovery_codes_remaining({ count: remaining })}
		>
			<Button variant="outline" onclick={() => (checkOpen = true)}
				>{m.settings_check_recovery_codes()}</Button
			>
			<Button variant="outline" onclick={() => (replaceOpen = true)}
				>{m.settings_generate_recovery_codes()}</Button
			>
		</SettingRow>
	{/if}
</SettingSection>

<ConfirmDialog
	bind:open={setupOpen}
	{security}
	title={m.settings_authenticator()}
	description={m.postmovo_settings_two_step_start()}
	confirmLabel={m.compose_ai_continue()}
	onconfirm={start}
	testId="two-step-start"
/>
<ConfirmDialog
	bind:open={checkOpen}
	{security}
	title={m.settings_check_recovery_codes()}
	confirmLabel={m.compose_ai_continue()}
	onconfirm={check}
/>
<ConfirmDialog
	bind:open={replaceOpen}
	{security}
	title={m.settings_generate_recovery_codes()}
	description={m.settings_recovery_codes_old_active_until_replace()}
	confirmLabel={m.compose_ai_continue()}
	onconfirm={replace}
/>
<ConfirmDialog
	bind:open={turnOffOpen}
	{security}
	title={m.settings_disable_authenticator_title()}
	description={m.settings_disable_authenticator_body()}
	confirmLabel={m.postmovo_settings_turn_off()}
	destructive
	onconfirm={turnOff}
	testId="two-step-off"
/>
<AuthenticatorDialog {security} bind:setup bind:recovery ondone={() => (remaining = undefined)} />
