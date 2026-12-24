<script lang="ts">
	// The second half of a new sign-in email: the code that was sent to it.
	import { untrack } from 'svelte';
	import { get } from 'svelte/store';
	import { authQueryKeys } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { client } from '#lib/api/client.ts';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { invalidateEmailChangeDependencies } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import type { EmailChangeSummary } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import type { Security } from './security.svelte.ts';

	let {
		open = $bindable(false),
		security,
		change
	}: { open?: boolean; security: Security; change: EmailChangeSummary } = $props();

	const uid = $props.id();
	let code = $state('');
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		void open;
		untrack(() => {
			code = '';
			failure = '';
		});
	});

	async function run(work: () => Promise<void>) {
		if (busy) return;
		busy = true;
		failure = '';
		try {
			await work();
		} catch (cause) {
			failure = toUserMessage(cause, m.settings_email_change_failed());
		} finally {
			busy = false;
		}
	}

	function confirm(event: SubmitEvent) {
		event.preventDefault();
		if (code.length !== 6) return;
		void run(async () => {
			const samePerson = security.begin();
			const result = await client.POST('/auth/email-change/{id}/confirm', {
				params: { path: { id: change.id } },
				body: { code }
			});
			if (result.error !== undefined) throw apiProblem(result);
			const user = get(auth).user;
			if (!samePerson() || !user) return;
			const { email, revoked_sessions: signedOut } = result.data;
			auth.setUser({ ...user, email });
			queryClient.setQueryData(authQueryKeys.emailChange(), { pending: undefined });
			if (security.status)
				security.update({ ...security.status, user: { ...security.status.user, email } });
			open = false;
			showToast(
				signedOut === 1
					? m.settings_email_change_completed_one()
					: m.settings_email_change_completed({ count: signedOut }),
				'success'
			);
			await invalidateEmailChangeDependencies(
				queryClient,
				workspaceCtx.workspaces.map((workspace) => workspace.id)
			);
		});
	}

	const resend = () =>
		run(async () => {
			const samePerson = security.begin();
			const result = await client.POST('/auth/email-change/{id}/resend', {
				params: { path: { id: change.id } }
			});
			if (result.error !== undefined) throw apiProblem(result);
			if (!samePerson()) return;
			queryClient.setQueryData(authQueryKeys.emailChange(), { pending: result.data });
			showToast(m.settings_email_change_sent(), 'success');
		});

	const cancel = () =>
		run(async () => {
			const samePerson = security.begin();
			const result = await client.DELETE('/auth/email-change/{id}', {
				params: { path: { id: change.id } }
			});
			if (result.error !== undefined) throw apiProblem(result);
			if (!samePerson()) return;
			open = false;
			queryClient.setQueryData(authQueryKeys.emailChange(), { pending: undefined });
			showToast(m.settings_email_change_canceled(), 'success');
		});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md" data-testid="email-code">
		<Dialog.Header>
			<Dialog.Title>{m.settings_confirm_email_change()}</Dialog.Title>
			<Dialog.Description
				>{m.settings_email_change_pending({ email: change.new_email })}</Dialog.Description
			>
		</Dialog.Header>
		<form class="grid gap-4" novalidate onsubmit={confirm}>
			<FormField
				id={`${uid}-code`}
				label={m.settings_email_change_code()}
				description={m.settings_email_change_code_help()}
			>
				{#snippet children({ id, describedBy })}
					<Input
						{id}
						inputmode="numeric"
						maxlength={6}
						autocomplete="one-time-code"
						aria-describedby={describedBy}
						bind:value={code}
					/>
				{/snippet}
			</FormField>
			<div class="flex flex-wrap gap-2">
				<Button type="button" variant="outline" size="sm" disabled={busy} onclick={resend}
					>{m.common_send_a_new_code()}</Button
				>
				<Button type="button" variant="ghost" size="sm" disabled={busy} onclick={cancel}
					>{m.settings_cancel_email_change()}</Button
				>
			</div>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
					>{m.common_close()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || code.length !== 6}
					>{m.settings_confirm_email_change()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
