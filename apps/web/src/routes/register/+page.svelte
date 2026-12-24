<script lang="ts">
	import { auth } from '#lib/stores/auth.ts';
	import { ThemeIcon, ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import PasswordField from '#lib/components/password-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import AuthShell from '#lib/postmovo/auth/auth-shell.svelte';
	import AuthDivider from '#lib/postmovo/auth/auth-divider.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { FREE_CHANNEL_LIMIT } from '#lib/postmovo/billing/plans.ts';
	import { safeSameOriginRedirect } from '#lib/redirects.ts';
	import { captureTelemetryEvent } from '@openpost/telemetry';
	import { onDestroy, onMount } from 'svelte';
	import type { AuthConfiguration } from '#lib/api/client.ts';
	import type { OIDCProvider } from '#lib/api/client.ts';
	import AuthProviderButtons from '#lib/components/auth-provider-buttons.svelte';
	import {
		PASSWORD_MAX_CHARACTERS,
		PASSWORD_MIN_CHARACTERS,
		passwordCharacterCount
	} from '#lib/password-policy.ts';
	import {
		authConfigurationQueryOptions,
		authQueryKeys,
		oidcProvidersQueryOptions
	} from '@openpost/query-catalog';
	import { authQueryAPI } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { personalProviders } from '#lib/postmovo/auth/personal-providers.ts';
	import { captureReferral } from '#lib/postmovo/referral/referral.ts';
	import { currentArrival, rememberArrival } from '#lib/postmovo/sign-up-origin.ts';
	import {
		invitationTokenFromRedirect,
		loadInvitationPreview,
		type InvitationPreview
	} from '#lib/invitations.ts';

	let email = $state('');
	let invitation = $state.raw<InvitationPreview | null>(null);
	// An invitation link still admits its invitee when public registration is closed.
	const invitationToken = invitationTokenFromRedirect(page.url);
	// PostMovo fork: a Refer a Friend link's code waits here until the account exists.
	captureReferral(page.url);
	rememberArrival(page.url, document.referrer);
	const passwordRegistrationAllowed = (configuration: AuthConfiguration | null) =>
		Boolean(configuration && (configuration.registration_enabled || invitationToken));
	let password = $state('');
	let confirmPassword = $state('');
	let error = $state('');
	let emailTaken = $state(false);
	let isLoading = $state(false);
	let acceptedLegal = $state(false);
	let authConfiguration = $state<AuthConfiguration | null>(null);
	let configurationLoading = $state(true);
	let invitationLoading = $state(Boolean(invitationToken));
	let providerLoadError = $state(false);
	let configurationLoadError = $state(false);
	let oidcProviders = $state.raw<OIDCProvider[]>([]);
	let registrationRequestSequence = 0;
	let active = true;
	// PostMovo: sign-up offers Google, Apple and email.
	const signupProviders = $derived(personalProviders(oidcProviders));
	const passwordLength = $derived(passwordCharacterCount(password));
	const passwordHasMinimum = $derived(passwordLength >= PASSWORD_MIN_CHARACTERS);
	const passwordsMatch = $derived(confirmPassword.length > 0 && confirmPassword === password);

	async function loadConfiguration() {
		const configurationOptions = authConfigurationQueryOptions(authQueryAPI);
		const providerOptions = oidcProvidersQueryOptions(authQueryAPI);
		const cachedConfiguration = queryClient.getQueryData<AuthConfiguration>(
			authQueryKeys.configuration()
		);
		const cachedProviders = queryClient.getQueryData<OIDCProvider[]>(authQueryKeys.oidcProviders());
		if (cachedConfiguration) authConfiguration = cachedConfiguration;
		if (cachedProviders) oidcProviders = cachedProviders;
		configurationLoading = !cachedConfiguration;
		error = '';
		providerLoadError = false;
		configurationLoadError = false;
		try {
			const results = await Promise.allSettled([
				queryClient.fetchQuery(configurationOptions),
				queryClient.fetchQuery(providerOptions)
			]);
			const configurationResult = results[0].status === 'fulfilled' ? results[0].value : null;
			const providerResult = results[1].status === 'fulfilled' ? results[1].value : null;

			if (!configurationResult && !authConfiguration) {
				error = m.auth_config_load_failed();
			} else if (configurationResult) {
				authConfiguration = configurationResult;
				if (!passwordRegistrationAllowed(configurationResult)) {
					error = m.auth_registration_disabled();
				}
			}

			if (providerResult) oidcProviders = providerResult;
			configurationLoadError = results[0].status === 'rejected';
			providerLoadError = results[1].status === 'rejected';

			if ((results[0].status === 'rejected' || providerLoadError) && !error) {
				error = m.auth_config_load_failed();
			}
		} catch {
			error = m.auth_config_load_failed();
		} finally {
			configurationLoading = false;
		}
	}

	onMount(() => {
		void loadInvitation();
		void loadConfiguration();
	});

	// An invitee signs up with the invited address and joins without creating a workspace.
	async function loadInvitation() {
		if (!invitationToken) return;
		const preview = await loadInvitationPreview(invitationToken).catch(() => null);
		if (active) invitationLoading = false;
		if (!active || !preview || preview.status !== 'pending') return;
		invitation = preview;
		email = preview.email;
	}

	onDestroy(() => {
		active = false;
		registrationRequestSequence += 1;
	});

	function registrationTarget() {
		const redirect = safeSameOriginRedirect(page.url, '');
		if (redirect.startsWith('/invite?')) return redirect;
		return redirect ? `/onboarding?redirect=${encodeURIComponent(redirect)}` : '/onboarding';
	}

	function oidcReturnTarget() {
		const target = new URL(registrationTarget(), page.url.href);
		target.searchParams.set('source', 'signup');
		return `${target.pathname}${target.search}`;
	}

	function loginTarget() {
		const redirect = safeSameOriginRedirect(page.url, '');
		return redirect ? `/login?redirect=${encodeURIComponent(redirect)}` : '/login';
	}

	function externalHref(href: string | undefined, fallback: string) {
		return { href: href || fallback } as const;
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		error = '';
		if (!authConfiguration) {
			error = m.auth_config_load_failed();
			return;
		}
		if (!passwordRegistrationAllowed(authConfiguration)) {
			error = m.auth_registration_disabled();
			return;
		}

		if (password !== confirmPassword) {
			error = m.auth_register_password_mismatch();
			return;
		}

		if (passwordLength < PASSWORD_MIN_CHARACTERS) {
			error = m.auth_register_password_short();
			return;
		}

		if (passwordLength > PASSWORD_MAX_CHARACTERS) {
			error = m.auth_register_password_long();
			return;
		}

		if (authConfiguration?.legal_acceptance_required && !acceptedLegal) {
			error = m.auth_register_legal_required();
			return;
		}

		const requestSequence = ++registrationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = registrationTarget();
		const isCurrentRequest = () =>
			active &&
			requestSequence === registrationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		isLoading = true;
		emailTaken = false;
		captureTelemetryEvent('signup started');

		const result = await auth.register({
			email,
			password,
			acceptedLegal,
			invitationToken: invitationToken || undefined,
			origin: currentArrival()
		});
		if (!isCurrentRequest()) return;

		if (result.success) {
			goto(resolveAppPath(target));
		} else if (result.requiresEmailVerification && result.emailVerificationID) {
			const query = new URLSearchParams({
				challenge: result.emailVerificationID,
				email: result.emailVerificationEmail ?? email,
				redirect: target,
				delivery: result.emailDeliveryStatus ?? 'sent'
			});
			goto(resolveAppPath(`/verify-email?${query}`));
		} else {
			error = result.error || m.auth_register_failed();
			emailTaken = result.emailTaken === true;
			isLoading = false;
		}
	}
</script>

<svelte:head>
	<title>{m.auth_register_title()}</title>
</svelte:head>

{#if (configurationLoading && !authConfiguration) || invitationLoading}
	<AuthShell title={m.preview_sign_up()} logoHref="/" loading loadingLabel={m.common_loading()} />
{:else}
	<AuthShell
		title={invitation
			? m.invite_landing_heading({ workspace: invitation.workspace_name })
			: m.preview_sign_up()}
		description={invitation
			? m.invite_register_description({ inviter: invitation.inviter_name })
			: authConfiguration?.plans_enabled
				? m.auth_register_description({ count: FREE_CHANNEL_LIMIT })
				: undefined}
		logoHref="/"
	>
		{#if error}
			<InlineNotice tone={authConfiguration ? 'warning' : 'error'} message={error} class="mb-4">
				{#snippet actions()}
					{#if !configurationLoading && (!authConfiguration || configurationLoadError || providerLoadError)}
						<Button variant="outline" size="sm" onclick={() => void loadConfiguration()}>
							{m.common_retry()}
						</Button>
					{:else if emailTaken}
						<Button variant="outline" size="sm" href={resolveAppPath(loginTarget())}>
							{m.common_sign_in()}
						</Button>
					{/if}
				{/snippet}
			</InlineNotice>
		{/if}

		{#if authConfiguration?.registration_enabled && signupProviders.length}
			<AuthProviderButtons
				providers={signupProviders}
				returnPath={oidcReturnTarget()}
				disabled={isLoading}
				signup={true}
				onstart={() => captureTelemetryEvent('signup started')}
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
					readonly={Boolean(invitation)}
					autocomplete="email"
					placeholder={m.auth_email_placeholder()}
				/>
			</div>

			<PasswordField
				id="password"
				label={m.common_password()}
				bind:value={password}
				required
				autocomplete="new-password"
				describedby="password-rules"
			/>

			<PasswordField
				id="confirmPassword"
				label={m.auth_confirm_password()}
				bind:value={confirmPassword}
				required
				autocomplete="new-password"
				describedby="password-rules"
			/>

			<ul id="password-rules" class="flex flex-wrap gap-x-4 gap-y-1 text-sm" aria-live="polite">
				{#each [{ met: passwordHasMinimum, label: m.auth_password_rule_minimum() }, { met: passwordsMatch, label: m.auth_password_rule_match() }] as rule (rule.label)}
					<li class="flex items-center gap-2" class:text-muted-foreground={!rule.met}>
						{#if rule.met}
							<ThemeIcon role="check" class="size-4 text-emerald-600 dark:text-emerald-400" />
						{:else}
							<ProtectedIcon icon="pending" class="size-4" />
						{/if}
						<span class="sr-only">
							{rule.met ? m.auth_password_rule_met() : m.auth_password_rule_pending()}
						</span>
						<span>{rule.label}</span>
					</li>
				{/each}
			</ul>

			{#if authConfiguration?.legal_acceptance_required}
				<div class="flex items-start gap-3 rounded-md border p-3">
					<Checkbox id="legal-acceptance" bind:checked={acceptedLegal} required />
					<Label for="legal-acceptance" class="block min-w-0 flex-1 text-sm leading-5 font-normal">
						{m.auth_register_legal_prefix()}
						<a
							{...externalHref(authConfiguration.terms_url, 'https://postmovo.com/terms')}
							target="_blank"
							rel="noreferrer"
							class="font-medium underline underline-offset-4 hover:no-underline"
							>{m.public_home_terms()}</a
						>
						{m.auth_register_legal_join()}
						<a
							{...externalHref(authConfiguration.privacy_url, 'https://postmovo.com/privacy')}
							target="_blank"
							rel="noreferrer"
							class="font-medium underline underline-offset-4 hover:no-underline"
							>{m.public_home_privacy()}</a
						>.
					</Label>
				</div>
			{/if}

			<Button
				type="submit"
				disabled={isLoading ||
					configurationLoading ||
					!authConfiguration ||
					!passwordRegistrationAllowed(authConfiguration) ||
					(Boolean(authConfiguration?.legal_acceptance_required) && !acceptedLegal)}
				variant="focal"
				class="mt-2 w-full gap-2"
			>
				{#if isLoading}
					<ProtectedIcon icon="loading" class="h-4 w-4 animate-spin motion-reduce:animate-none" />
					{m.auth_register_loading()}
				{:else}
					{m.common_create_account()}
				{/if}
			</Button>
		</form>

		<!-- PostMovo's terms are for its hosted service; a server of one's own shows its own, if any. -->
		{#if !authConfiguration?.legal_acceptance_required && (authConfiguration?.plans_enabled || authConfiguration?.terms_url)}
			<p class="mt-3 text-center text-xs text-muted-foreground">
				{m.auth_register_legal_notice()}
				<a
					{...externalHref(authConfiguration?.terms_url, 'https://postmovo.com/terms')}
					target="_blank"
					rel="noreferrer"
					class="underline underline-offset-4 hover:no-underline">{m.public_home_terms()}</a
				>
				·
				<a
					{...externalHref(authConfiguration?.privacy_url, 'https://postmovo.com/privacy')}
					target="_blank"
					rel="noreferrer"
					class="underline underline-offset-4 hover:no-underline">{m.public_home_privacy()}</a
				>
			</p>
		{/if}

		<p class="mt-4 text-center text-sm">
			{m.auth_register_have_account()}
			<a
				href={resolveAppPath(loginTarget())}
				class="inline-flex min-h-11 items-center px-1 font-medium underline underline-offset-4 hover:no-underline"
				>{m.common_sign_in()}</a
			>
		</p>
	</AuthShell>
{/if}
