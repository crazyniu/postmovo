<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { readQueryErrorMessage } from '#lib/query/error-message.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { ThemeIcon, ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import PasswordField from '#lib/components/password-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import AuthShell from '#lib/postmovo/auth/auth-shell.svelte';
	import AuthDivider from '#lib/postmovo/auth/auth-divider.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { safeSameOriginRedirect } from '#lib/redirects.ts';
	import { onDestroy, onMount } from 'svelte';
	import AuthProviderButtons from '#lib/components/auth-provider-buttons.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		authConfigurationQueryOptions,
		oidcProvidersQueryOptions
	} from '@openpost/query-catalog';
	import { authQueryAPI } from '#lib/query/auth.ts';
	import {
		invitationTokenFromRedirect,
		loadInvitationPreview,
		type InvitationPreview
	} from '#lib/invitations.ts';

	let email = $state('');
	let password = $state('');
	let totpCode = $state('');
	let recoveryCode = $state('');
	let mfaMode = $state<'totp' | 'recovery'>('totp');
	let error = $state('');
	let isLoading = $state(false);
	let mfaToken = $state('');
	let mfaMethods = $state<string[]>([]);
	let authenticationRequestSequence = 0;
	let active = true;
	const authConfigurationQuery = createQuery(() => authConfigurationQueryOptions(authQueryAPI));
	const oidcProvidersQuery = createQuery(() => oidcProvidersQueryOptions(authQueryAPI));
	const authConfiguration = $derived(authConfigurationQuery.data ?? null);
	const oidcProviders = $derived(oidcProvidersQuery.data ?? []);
	const queryLoadError = $derived(
		readQueryErrorMessage(authConfigurationQuery.error) ??
			readQueryErrorMessage(oidcProvidersQuery.error) ??
			''
	);

	const needsMfa = $derived(mfaToken.length > 0);
	// PostMovo: sign-in offers Google and email only.
	const visibleProviders = $derived(oidcProviders.filter((provider) => provider.id === 'google'));

	let invitation = $state.raw<InvitationPreview | null>(null);

	onMount(() => {
		const oidcError = page.url.searchParams.get('oidc_error');
		if (oidcError) error = oidcError;
		void loadInvitation();
	});

	async function loadInvitation() {
		const token = invitationTokenFromRedirect(page.url);
		if (!token) return;
		const preview = await loadInvitationPreview(token).catch(() => null);
		if (!active || !preview || preview.status !== 'pending') return;
		invitation = preview;
		if (!email) email = preview.email;
	}

	onDestroy(() => {
		active = false;
		authenticationRequestSequence += 1;
	});

	function loginTarget() {
		return safeSameOriginRedirect(page.url);
	}

	// PostMovo: a sign-in started by an assistant's connection names the app.
	const connectingClient = $derived.by(() => {
		const redirect = page.url.searchParams.get('redirect');
		if (!redirect) return '';
		try {
			const target = new URL(redirect, page.url.origin);
			if (target.origin !== page.url.origin || !target.pathname.endsWith('/oauth/authorize'))
				return '';
			const clientID = target.searchParams.get('client_id') ?? '';
			try {
				return new URL(clientID).hostname || clientID;
			} catch {
				return clientID;
			}
		} catch {
			return '';
		}
	});

	function registrationTarget() {
		const redirect = page.url.searchParams.get('redirect');

		return redirect ? `/register?redirect=${encodeURIComponent(redirect)}` : '/register';
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		const requestSequence = ++authenticationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = loginTarget();
		const isCurrentRequest = () =>
			active &&
			requestSequence === authenticationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		isLoading = true;

		const result = await auth.login(email, password);
		if (!isCurrentRequest()) return;

		if (result.success) {
			goto(resolveAppPath(target));
		} else if (result.requiresEmailVerification && result.emailVerificationID) {
			goto(
				resolveAppPath(
					emailVerificationPath(
						result.emailVerificationID,
						result.emailVerificationEmail ?? email,
						result.emailDeliveryStatus
					)
				)
			);
			return;
		} else if (result.requiresMfa && result.mfaToken) {
			mfaToken = result.mfaToken;
			mfaMethods = result.mfaMethods ?? [];
			totpCode = '';
			recoveryCode = '';
			mfaMode = mfaMethods.includes('totp') ? 'totp' : 'recovery';
		} else {
			error = result.error || m.auth_login_failed();
		}

		isLoading = false;
	}

	async function handleVerifyRecoveryCode(e: Event) {
		e.preventDefault();
		const requestSequence = ++authenticationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = loginTarget();
		const isCurrentRequest = () =>
			active &&
			requestSequence === authenticationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		isLoading = true;

		const result = await auth.verifyRecoveryCode(mfaToken, recoveryCode);
		if (!isCurrentRequest()) return;
		if (result.success) {
			goto(resolveAppPath(target));
		} else {
			error = result.error || m.auth_login_recovery_code_failed();
		}

		isLoading = false;
	}

	function emailVerificationPath(
		challengeID: string,
		verificationEmail: string,
		deliveryStatus: 'sent' | 'failed' | undefined
	) {
		const query = new URLSearchParams({
			challenge: challengeID,
			email: verificationEmail,
			redirect: loginTarget(),
			delivery: deliveryStatus ?? 'sent'
		});
		return `/verify-email?${query}`;
	}

	async function handleVerifyTOTP(e: Event) {
		e.preventDefault();
		if (totpCode.trim().length !== 6) return;
		const requestSequence = ++authenticationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = loginTarget();
		const isCurrentRequest = () =>
			active &&
			requestSequence === authenticationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		isLoading = true;

		const result = await auth.verifyTOTP(mfaToken, totpCode);
		if (!isCurrentRequest()) return;
		if (result.success) {
			goto(resolveAppPath(target));
		} else {
			error = result.error || m.auth_login_authenticator_failed();
		}

		isLoading = false;
	}

	async function handleVerifyPasskey() {
		const requestSequence = ++authenticationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = loginTarget();
		const isCurrentRequest = () =>
			active &&
			requestSequence === authenticationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		isLoading = true;

		const result = await auth.verifyPasskey(mfaToken);
		if (!isCurrentRequest()) return;
		if (result.success) {
			goto(resolveAppPath(target));
		} else {
			error = result.error || m.auth_login_passkey_failed();
		}

		isLoading = false;
	}

	function resetMfa() {
		authenticationRequestSequence += 1;
		mfaToken = '';
		mfaMethods = [];
		totpCode = '';
		recoveryCode = '';
		mfaMode = 'totp';
		error = '';
	}

	function setMfaMode(mode: 'totp' | 'recovery') {
		mfaMode = mode;
		error = '';
	}
</script>

<svelte:head>
	<title>{appBranding.title(m.auth_login_title())}</title>
</svelte:head>

<AuthShell
	title={needsMfa
		? m.auth_login_mfa_heading()
		: invitation
			? m.invite_landing_heading({ workspace: invitation.workspace_name })
			: m.common_sign_in()}
	description={!needsMfa && invitation
		? m.invite_login_description({ inviter: invitation.inviter_name })
		: undefined}
	logoHref="/"
>
	{#snippet lead()}
		{#if connectingClient && !needsMfa}
			<div
				class="mb-6 flex items-center gap-3 rounded-lg border bg-muted/50 px-3.5 py-3 text-sm"
				data-testid="login-connecting-app"
			>
				<span
					class="flex size-8 shrink-0 items-center justify-center rounded-md bg-foreground text-sm font-bold text-background uppercase"
					aria-hidden="true">{connectingClient.slice(0, 1)}</span
				>
				<span
					>{m.postmovo_login_connecting({
						client: connectingClient,
						app: appBranding.profile.display_name
					})}</span
				>
			</div>
		{/if}
	{/snippet}
	{#if error}
		<InlineNotice tone="error" message={error} class="mb-4" />
	{/if}
	{#if queryLoadError}
		<InlineNotice tone="warning" message={queryLoadError} class="mb-4">
			{#snippet actions()}
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() =>
						void Promise.all([authConfigurationQuery.refetch(), oidcProvidersQuery.refetch()])}
				>
					{m.common_retry()}
				</Button>
			{/snippet}
		</InlineNotice>
	{/if}

	{#if needsMfa}
		<div class="space-y-4">
			{#if mfaMethods.includes('passkey')}
				<Button
					type="button"
					class="w-full gap-2"
					onclick={handleVerifyPasskey}
					disabled={isLoading}
				>
					{#if isLoading}
						<ProtectedIcon icon="loading" class="h-4 w-4 animate-spin motion-reduce:animate-none" />
						{m.auth_login_passkey_loading()}
					{:else}
						<ThemeIcon role="key" class="h-4 w-4" />
						{m.auth_login_passkey_submit()}
					{/if}
				</Button>
			{/if}

			{#if mfaMode === 'totp' && mfaMethods.includes('totp')}
				<form onsubmit={handleVerifyTOTP} class="space-y-4">
					<div class="space-y-2">
						<Label for="totpCode">{m.auth_login_authenticator_code()}</Label>
						<Input
							id="totpCode"
							bind:value={totpCode}
							inputmode="numeric"
							autocomplete="one-time-code"
							pattern="[0-9]*"
							maxlength={6}
							placeholder="123456"
							required
						/>
					</div>

					<Button
						type="submit"
						disabled={isLoading || totpCode.trim().length !== 6}
						class="w-full gap-2"
					>
						{#if isLoading}
							<ProtectedIcon
								icon="loading"
								class="h-4 w-4 animate-spin motion-reduce:animate-none"
							/>
							{m.common_verifying()}
						{:else}
							<ThemeIcon role="security" class="h-4 w-4" />
							{m.auth_login_verify_code()}
						{/if}
					</Button>
				</form>
			{:else if mfaMode === 'recovery' && mfaMethods.includes('recovery_code')}
				<form onsubmit={handleVerifyRecoveryCode} class="space-y-4">
					<div class="space-y-2">
						<Label for="recoveryCode">{m.auth_login_recovery_code()}</Label>
						<Input
							id="recoveryCode"
							bind:value={recoveryCode}
							autocomplete="one-time-code"
							autocapitalize="characters"
							spellcheck={false}
							maxlength={32}
							placeholder="XXXX-XXXX-XXXX-XXXX"
							required
						/>
						<p class="text-sm text-muted-foreground">
							{m.auth_login_recovery_code_help()}
						</p>
					</div>

					<Button
						type="submit"
						disabled={isLoading || recoveryCode.trim().length < 16}
						class="w-full gap-2"
					>
						{#if isLoading}
							<ProtectedIcon
								icon="loading"
								class="h-4 w-4 animate-spin motion-reduce:animate-none"
							/>
							{m.common_verifying()}
						{:else}
							<ThemeIcon role="security" class="h-4 w-4" />
							{m.auth_login_verify_recovery_code()}
						{/if}
					</Button>
				</form>
			{/if}

			{#if mfaMethods.includes('recovery_code') && mfaMode !== 'recovery'}
				<Button
					type="button"
					variant="outline"
					class="w-full"
					onclick={() => setMfaMode('recovery')}
					disabled={isLoading}
				>
					{m.auth_login_use_recovery_code()}
				</Button>
			{:else if mfaMode === 'recovery' && mfaMethods.includes('totp')}
				<Button
					type="button"
					variant="outline"
					class="w-full"
					onclick={() => setMfaMode('totp')}
					disabled={isLoading}
				>
					{m.auth_login_use_authenticator()}
				</Button>
			{/if}

			<Button type="button" variant="ghost" class="w-full" onclick={resetMfa} disabled={isLoading}>
				{m.auth_login_different_account()}
			</Button>
		</div>
	{:else}
		{#if visibleProviders.length}
			<AuthProviderButtons
				providers={visibleProviders}
				returnPath={loginTarget()}
				disabled={isLoading}
				onerror={(message) => (error = message)}
			/>

			<AuthDivider />
		{/if}

		<form onsubmit={handleSubmit} class="space-y-4">
			<div class="space-y-2">
				<Label for="email">{m.common_email()}</Label>
				<Input
					type="email"
					id="email"
					bind:value={email}
					required
					autocomplete="email"
					placeholder={m.auth_email_placeholder()}
				/>
			</div>

			<PasswordField
				id="password"
				label={m.common_password()}
				bind:value={password}
				required
				autocomplete="current-password"
			/>

			<Button
				type="submit"
				variant="focal"
				disabled={isLoading}
				class="mt-4 h-13 w-full gap-2 rounded-lg text-base"
			>
				{#if isLoading}
					<ProtectedIcon icon="loading" class="h-4 w-4 animate-spin motion-reduce:animate-none" />
					{m.auth_login_loading()}
				{:else}
					{m.common_sign_in()}
				{/if}
			</Button>
		</form>

		<div class="mt-4 flex flex-col items-center text-sm">
			<p>
				{m.auth_login_no_account()}
				<a
					href={resolveAppPath(registrationTarget())}
					class="inline-flex min-h-11 items-center px-1 font-medium underline underline-offset-4 hover:text-primary"
				>
					{authConfiguration?.waitlist_enabled ? m.waitlist_submit() : m.auth_login_create_one()}
				</a>
			</p>
			{#if authConfiguration?.password_reset_enabled}
				<a
					href={resolveAppPath('/forgot-password')}
					class="inline-flex min-h-11 items-center px-1 underline underline-offset-4 hover:text-primary"
					>{m.auth_login_forgot_password()}</a
				>
			{/if}
		</div>
	{/if}
</AuthShell>
