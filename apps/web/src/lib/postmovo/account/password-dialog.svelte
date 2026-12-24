<script lang="ts">
	// A new password, or the first one of a person who signs in without.
	import { untrack } from 'svelte';
	import { Input } from '@openpost/ui/components/input';
	import { client } from '#lib/api/client.ts';
	import FormField from '#lib/components/form-field.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { invalidatePasswordChangeDependencies } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { showToast } from '#lib/toast.ts';
	import ConfirmDialog from './confirm-dialog.svelte';
	import { reloadPerson } from './reload-person.ts';
	import { answered, type Security } from './security.svelte.ts';

	let { open = $bindable(false), security }: { open?: boolean; security: Security } = $props();

	const uid = $props.id();
	const shortest = 12;
	let next = $state('');
	let again = $state('');
	let nextLeft = $state(false);
	let againLeft = $state(false);

	$effect(() => {
		void open;
		untrack(() => {
			next = '';
			again = '';
			nextLeft = false;
			againLeft = false;
		});
	});

	const title = $derived(
		security.hasPassword ? m.settings_change_password() : m.settings_set_password()
	);

	async function change(password: string): Promise<boolean> {
		const samePerson = security.begin();
		const permission = await security.permissionWithoutPassword(
			'security.password.change',
			samePerson
		);
		if (permission === null) return false;
		const { revoked_sessions: signedOut } = answered(
			await client.POST('/auth/password', {
				body: {
					current_password: password,
					new_password: next,
					reauth_grant: permission || undefined
				}
			}),
			password
		);
		if (!samePerson()) return true;
		showToast(m.settings_change_password_success({ count: signedOut }), 'success');
		await invalidatePasswordChangeDependencies(queryClient);
		await reloadPerson(samePerson);
		return true;
	}
</script>

<ConfirmDialog
	bind:open
	{security}
	{title}
	confirmLabel={title}
	ready={next.length >= shortest && next === again}
	onconfirm={change}
	testId="password-dialog"
>
	<FormField
		id={`${uid}-next`}
		label={m.settings_new_password()}
		error={next && next.length < shortest ? m.auth_register_password_short() : ''}
		touched={nextLeft}
	>
		{#snippet children({ id, describedBy, invalid })}
			<Input
				{id}
				type="password"
				autocomplete="new-password"
				aria-describedby={describedBy}
				aria-invalid={invalid}
				bind:value={next}
				onblur={() => (nextLeft = true)}
			/>
		{/snippet}
	</FormField>
	<FormField
		id={`${uid}-again`}
		label={m.settings_confirm_new_password()}
		error={again && again !== next ? m.auth_register_password_mismatch() : ''}
		touched={againLeft}
	>
		{#snippet children({ id, describedBy, invalid })}
			<Input
				{id}
				type="password"
				autocomplete="new-password"
				aria-describedby={describedBy}
				aria-invalid={invalid}
				bind:value={again}
				onblur={() => (againLeft = true)}
			/>
		{/snippet}
	</FormField>
</ConfirmDialog>
