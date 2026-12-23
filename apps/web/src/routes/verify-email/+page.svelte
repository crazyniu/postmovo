<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { goto } from '$app/navigation';
	import { ThemeIcon, ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { page } from '$app/state';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import AuthShell from '#lib/postmovo/auth/auth-shell.svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { m } from '#lib/paraglide/messages.js';
	import { safeSameOriginRedirect } from '#lib/redirects.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { onMount } from 'svelte';

	let challengeID = $state(page.url.searchParams.get('challenge') ?? '');
	let email = $state(page.url.searchParams.get('email') ?? '');
	let deliveryStatus = $state(page.url.searchParams.get('delivery') ?? 'sent');
	let code = $state('');
	let error = $state('');
	let notice = $state('');
	let isVerifying = $state(false);
	let isResending = $state(false);
	let resendSeconds = $state(page.url.searchParams.get('delivery') === 'sent' ? 60 : 0);
	let verificationRequestSequence = 0;
	let resendRequestSequence = 0;
	let active = true;
	const canVerify = $derived(challengeID.length > 0 && /^\d{6}$/.test(code));

	const description = $derived(
		challengeID && email ? m.auth_verify_email_description({ email }) : undefined
	);

	onMount(() => {
		const timer = window.setInterval(() => {
			if (resendSeconds > 0) resendSeconds -= 1;
		}, 1000);
		return () => {
			active = false;
			window.clearInterval(timer);
			verificationRequestSequence += 1;
			resendRequestSequence += 1;
		};
	});

	async function verify(event: SubmitEvent) {
		event.preventDefault();
		if (!canVerify || isVerifying || isResending) return;

		resendRequestSequence += 1;
		const requestSequence = ++verificationRequestSequence;
		const route = `${window.location.pathname}${window.location.search}`;
		const target = safeSameOriginRedirect(page.url);
		const isCurrentRequest = () =>
			active &&
			requestSequence === verificationRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		notice = '';
		isVerifying = true;
		const result = await auth.verifyEmail(challengeID, code);
		if (!isCurrentRequest()) return;
		if (result.success) {
			resendRequestSequence += 1;
			await goto(resolveAppPath(target));
			return;
		}
		error = result.error ?? m.auth_verify_email_invalid();
		isVerifying = false;
	}

	async function resend() {
		if (!challengeID || resendSeconds > 0 || isResending || isVerifying) return;

		const requestSequence = ++resendRequestSequence;
		const sourceURL = new URL(page.url.href);
		const route = `${sourceURL.pathname}${sourceURL.search}`;
		const pendingChallengeID = challengeID;
		const isCurrentRequest = () =>
			active &&
			requestSequence === resendRequestSequence &&
			`${window.location.pathname}${window.location.search}` === route;
		error = '';
		notice = '';
		isResending = true;
		const result = await auth.resendEmailVerification(pendingChallengeID);
		if (!isCurrentRequest()) return;
		isResending = false;
		if (!result.requiresEmailVerification || !result.emailVerificationID) {
			error = result.error ?? m.auth_verify_email_delivery_failed();
			return;
		}

		challengeID = result.emailVerificationID;
		email = result.emailVerificationEmail ?? email;
		deliveryStatus = result.emailDeliveryStatus ?? 'sent';
		code = '';
		if (deliveryStatus === 'sent') {
			notice = m.auth_verify_email_resent();
			resendSeconds = 60;
		} else {
			error = m.auth_verify_email_delivery_failed();
		}

		const query = new URLSearchParams({
			challenge: challengeID,
			email,
			delivery: deliveryStatus,
			redirect: safeSameOriginRedirect(sourceURL)
		});
		if (!isCurrentRequest()) return;
		await goto(resolveAppPath(`/verify-email?${query}`), {
			replace: true,
			reset: false
		});
	}
</script>

<svelte:head>
	<title>{appBranding.title(m.auth_verify_email_title())}</title>
</svelte:head>

{#snippet icon()}
	<ThemeIcon role="mail" class="size-6" />
{/snippet}

<AuthShell title={m.auth_forgot_success_title()} {description} {icon} logoHref="/">
	{#if !challengeID}
		<InlineNotice tone="error" message={m.auth_verify_email_invalid()} />

		<Button variant="outline" class="mt-4 w-full" href={resolve('login')}
			>{m.auth_verify_email_back_to_login()}</Button
		>
	{:else}
		{#if deliveryStatus === 'failed'}
			<InlineNotice tone="warning" message={m.auth_verify_email_delivery_failed()} class="mb-4" />
		{/if}
		{#if error}
			<InlineNotice tone="error" message={error} class="mb-4" />
		{:else if notice}
			<InlineNotice tone="success" message={notice} class="mb-4" />
		{/if}

		<form class="space-y-4" onsubmit={verify}>
			<div class="space-y-2">
				<Label for="verification-code">{m.auth_verify_email_code()}</Label>
				<Input
					id="verification-code"
					bind:value={code}
					inputmode="numeric"
					autocomplete="one-time-code"
					pattern={'[0-9]{6}'}
					maxlength={6}
					placeholder="123456"
					class="text-center font-mono text-lg tracking-[0.35em]"
					disabled={isVerifying || isResending}
					required
				/>
			</div>

			<Button
				type="submit"
				class="w-full gap-2"
				disabled={!canVerify || isVerifying || isResending}
			>
				{#if isVerifying}
					<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
					{m.common_verifying()}
				{:else}
					{m.auth_verify_email_submit()}
				{/if}
			</Button>
		</form>

		<Button
			type="button"
			variant="ghost"
			class="mt-2 w-full"
			disabled={isResending || isVerifying || resendSeconds > 0}
			onclick={() => void resend()}
		>
			{#if isResending}
				<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
				{m.auth_forgot_loading()}
			{:else if resendSeconds > 0}
				{m.auth_verify_email_resend_in({ seconds: resendSeconds })}
			{:else}
				{m.common_send_a_new_code()}
			{/if}
		</Button>
	{/if}
</AuthShell>
