<script lang="ts">
	// How the person signs in: their email, their password, and accounts of
	// other services.
	import { createQuery } from '@tanstack/svelte-query';
	import {
		authQueryKeys,
		emailChangeStatusQueryOptions,
		linkableOIDCProvidersQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { client } from '#lib/api/client.ts';
	import { startOIDCIdentityLink } from '#lib/auth/reauth.ts';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { UserFacingError } from '#lib/errors.ts';
	import { dotted, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { authQueryAPI } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import type { OIDCIdentitySummary } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { showToast } from '#lib/toast.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import ConfirmDialog from './confirm-dialog.svelte';
	import EmailCodeDialog from './email-code-dialog.svelte';
	import PasswordDialog from './password-dialog.svelte';
	import { reloadPerson } from './reload-person.ts';
	import { answered, type Security } from './security.svelte.ts';

	let { security }: { security: Security } = $props();

	const uid = $props.id();
	const email = $derived(security.status?.user.email ?? $auth.user?.email ?? '');

	const emailChange = createQuery(() => emailChangeStatusQueryOptions(authQueryAPI));
	const waiting = $derived(emailChange.data?.pending ?? undefined);
	let emailOpen = $state(false);
	let codeOpen = $state(false);
	let newEmail = $state('');

	let passwordOpen = $state(false);

	const providersQuery = createQuery(() => linkableOIDCProvidersQueryOptions(authQueryAPI));
	const unlinked = $derived(
		(providersQuery.data ?? []).filter(
			(provider) => !security.identities.some((identity) => identity.provider_id === provider.id)
		)
	);
	let linking = $state.raw<{ id: string; name: string }>();
	let linkOpen = $state(false);
	let unlinking = $state.raw<OIDCIdentitySummary>();
	let unlinkOpen = $state(false);

	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));
	function identityLine(identity: OIDCIdentitySummary): string {
		return dotted([
			identity.linked_email || identity.linked_name || email,
			identity.last_login_at
				? m.settings_token_last_used({ date: day.format(new Date(identity.last_login_at)) })
				: m.settings_identity_linked_on({ date: day.format(new Date(identity.created_at)) })
		]);
	}

	async function requestEmail(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const permission = await security.permission('identity.email.change', samePerson, password);
		if (permission === null) return false;
		const result = await client.POST('/auth/email-change', {
			body: { new_email: newEmail.trim(), reauth_grant: permission }
		});
		if (result.response.status === 409)
			throw new UserFacingError(m.settings_email_change_conflict());
		if (result.response.status === 503)
			throw new UserFacingError(m.settings_email_change_delivery_failed());
		const pending = answered(result);
		if (!samePerson()) return true;
		queryClient.setQueryData(authQueryKeys.emailChange(), { pending });
		newEmail = '';
		codeOpen = true;
		return true;
	}

	async function link(password: string): Promise<boolean> {
		if (!linking) return true;
		const samePerson = security.begin();
		const permission = await security.permission('identity.link', samePerson, password);
		// The browser goes to the other service and comes back here.
		if (permission !== null) await startOIDCIdentityLink(linking.id, permission, samePerson);
		return false;
	}

	async function unlink(password: string): Promise<boolean> {
		if (!unlinking) return true;
		const samePerson = security.begin();
		const permission = await security.permission('identity.unlink', samePerson, password);
		if (permission === null) return false;
		const result = await client.DELETE('/auth/oidc/identities/{identity_id}', {
			params: { path: { identity_id: unlinking.id } },
			body: { reauth_grant: permission }
		});
		if (result.response.status === 400)
			throw new UserFacingError(m.settings_identity_final_credential());
		if (result.error !== undefined) answered(result);
		if (!samePerson()) return true;
		showToast(m.settings_identity_unlinked(), 'success');
		await Promise.all(
			[
				authQueryKeys.security(),
				authQueryKeys.oidcIdentities(),
				authQueryKeys.linkableOIDCProviders()
			].map((queryKey) => queryClient.invalidateQueries({ queryKey }))
		);
		await reloadPerson(samePerson);
		return true;
	}
</script>

<SettingSection title={m.settings_security_sign_in()} description={m.postmovo_settings_sign_in()}>
	{#if security.error}
		<SettingRow label={m.common_email()} description={email}>
			{#snippet below()}
				<InlineNotice tone="error" message={security.error}>
					{#snippet actions()}
						<Button variant="outline" onclick={security.retry}>{m.common_retry()}</Button>
					{/snippet}
				</InlineNotice>
			{/snippet}
		</SettingRow>
	{:else}
		<SettingRow
			label={m.common_email()}
			description={waiting
				? dotted([email, m.settings_email_change_pending({ email: waiting.new_email })])
				: email}
			testId="sign-in-email"
		>
			<Button
				variant="outline"
				disabled={!security.ready || emailChange.isPending}
				onclick={() => (waiting ? (codeOpen = true) : (emailOpen = true))}
				>{waiting ? m.postmovo_settings_enter_code() : m.postmovo_schedule_change_zone()}</Button
			>
		</SettingRow>
		<SettingRow label={m.common_password()} testId="sign-in-password">
			<Button variant="outline" disabled={!security.ready} onclick={() => (passwordOpen = true)}
				>{security.ready && !security.hasPassword
					? m.settings_set_password()
					: m.settings_change_password()}</Button
			>
		</SettingRow>
		{#each security.identities as identity (identity.id)}
			<SettingRow
				label={identity.provider_name}
				description={identityLine(identity)}
				testId="sign-in-linked"
			>
				<Button
					variant="outline"
					onclick={() => {
						unlinking = identity;
						unlinkOpen = true;
					}}>{m.settings_unlink_identity()}</Button
				>
			</SettingRow>
		{/each}
		{#each unlinked as provider (provider.id)}
			<SettingRow label={provider.name} description={m.postmovo_settings_not_linked()}>
				<Button
					variant="outline"
					disabled={!security.ready}
					onclick={() => {
						linking = provider;
						linkOpen = true;
					}}>{m.settings_link_identity({ provider: provider.name })}</Button
				>
			</SettingRow>
		{/each}
	{/if}
</SettingSection>

<ConfirmDialog
	bind:open={emailOpen}
	{security}
	title={m.postmovo_settings_change_email()}
	confirmLabel={m.settings_start_email_change()}
	ready={Boolean(newEmail.trim())}
	onconfirm={requestEmail}
	testId="email-dialog"
>
	<FormField id={`${uid}-email`} label={m.settings_new_email()}>
		{#snippet children({ id, describedBy })}
			<Input
				{id}
				type="email"
				autocomplete="email"
				aria-describedby={describedBy}
				bind:value={newEmail}
			/>
		{/snippet}
	</FormField>
</ConfirmDialog>
{#if waiting}<EmailCodeDialog bind:open={codeOpen} {security} change={waiting} />{/if}
<PasswordDialog bind:open={passwordOpen} {security} />
<ConfirmDialog
	bind:open={linkOpen}
	{security}
	title={m.settings_link_identity({ provider: linking?.name ?? '' })}
	description={m.settings_linked_identities_boundary()}
	confirmLabel={m.compose_ai_continue()}
	onconfirm={link}
/>
<ConfirmDialog
	bind:open={unlinkOpen}
	{security}
	title={m.settings_unlink_identity_title()}
	description={m.settings_unlink_identity_body()}
	confirmLabel={m.settings_unlink_identity()}
	destructive
	onconfirm={unlink}
	testId="unlink-dialog"
/>
