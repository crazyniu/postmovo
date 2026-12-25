<script lang="ts">
	import { resolve } from '$app/paths';
	import { Spinner } from '@openpost/ui/components/spinner';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import AuthShell from '#lib/postmovo/auth/auth-shell.svelte';
	import { client } from '#lib/api/client.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { createQuery } from '@tanstack/svelte-query';
	import { authConfigurationQueryOptions } from '@openpost/query-catalog';
	import { authQueryAPI } from '#lib/query/auth.ts';

	let email = $state('');
	let error = $state('');
	let loading = $state(false);
	let submitted = $state(false);
	const authConfigurationQuery = createQuery(() => authConfigurationQueryOptions(authQueryAPI));
	const authConfiguration = $derived(authConfigurationQuery.data ?? null);
	const configurationLoading = $derived(authConfigurationQuery.isPending);
	const resetUnavailable = $derived(
		!configurationLoading && authConfiguration !== null && !authConfiguration.password_reset_enabled
	);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		loading = true;
		const { error: responseError, response } = await client.POST('/auth/password-reset/request', {
			body: { email }
		});
		loading = false;
		if (responseError) {
			error = toUserMessage(
				apiProblem({ error: responseError, response }),
				m.settings_action_failed()
			);
			return;
		}
		submitted = true;
	}
</script>

<svelte:head>
	<title>{m.auth_forgot_title()}</title>
</svelte:head>

{#if submitted}
	{#snippet successIcon()}
		<ProtectedIcon icon="success" class="size-6 text-emerald-600 dark:text-emerald-400" />
	{/snippet}
	<AuthShell
		title={m.auth_forgot_success_title()}
		description={m.auth_forgot_success_description()}
		icon={successIcon}
	>
		<Button href={resolve('login')} class="h-13 w-full text-base">{m.common_sign_in()}</Button>
	</AuthShell>
{:else}
	<AuthShell title={m.auth_forgot_heading()} description={m.auth_forgot_description()} logoHref="/">
		{#if error}
			<InlineNotice tone="error" message={error} class="mb-4" />
		{/if}
		{#if authConfigurationQuery.isError}
			<InlineNotice
				tone={authConfiguration ? 'warning' : 'error'}
				message={toUserMessage(authConfigurationQuery.error, m.auth_config_load_failed())}
				class="mb-4"
			>
				{#snippet actions()}
					<Button
						type="button"
						variant="outline"
						class="mb-4"
						onclick={() => void authConfigurationQuery.refetch()}
					>
						{m.common_retry()}
					</Button>
				{/snippet}
			</InlineNotice>
		{/if}

		{#if resetUnavailable}
			<InlineNotice tone="info" class="mb-4">
				<p>{m.auth_forgot_unavailable()}</p>
				{#if authConfiguration?.support_email}
					{@const supportEmail = authConfiguration.support_email}
					<p class="mt-1">
						<a class="font-medium underline" href={`mailto:${supportEmail}`}>
							{m.auth_forgot_contact_support({ email: supportEmail })}
						</a>
					</p>
				{/if}
			</InlineNotice>
		{/if}

		<!-- Without email delivery there is nothing to submit; the notice is the next step. -->
		{#if !resetUnavailable}
			<form onsubmit={submit} class="space-y-4">
				<div class="space-y-2">
					<Label for="email">{m.common_email()}</Label>
					<Input
						id="email"
						type="email"
						bind:value={email}
						autocomplete="email"
						placeholder={m.auth_email_placeholder()}
						required
					/>
				</div>
				<Button
					type="submit"
					class="w-full gap-2"
					disabled={loading || configurationLoading || !authConfiguration?.password_reset_enabled}
				>
					{#if loading}<Spinner />{/if}
					{loading ? m.auth_forgot_loading() : m.auth_forgot_submit()}
				</Button>
			</form>
		{/if}

		<p class="mt-6 text-center text-sm">
			<a
				href={resolve('login')}
				class="inline-flex min-h-11 items-center font-medium underline underline-offset-4 hover:no-underline"
				>{m.common_sign_in()}</a
			>
		</p>
	</AuthShell>
{/if}
