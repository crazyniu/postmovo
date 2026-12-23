<script lang="ts">
	// Someone removed from their last workspace has no Settings to open, so the
	// page that offers a new workspace also lets them sign out or delete the account.
	import { onDestroy } from 'svelte';
	import { get } from 'svelte/store';
	import { goto } from '$app/navigation';
	import { oidcIdentitiesQueryOptions, securityStatusQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import DeleteAccountDialog from '#lib/components/delete-account-dialog.svelte';
	import { client, type AccountDeletionImpact } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { authQueryAPI } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { queryGET } from '#lib/query/transport.ts';
	import { activeReauthProviderID } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';

	interface Review {
		impact: AccountDeletionImpact;
		hasPassword: boolean;
		hasPasskey: boolean;
		reauthProviderID: string;
	}

	const email = $derived($auth.user?.email ?? '');
	let busy = $state(false);
	let open = $state(false);
	let review = $state.raw<Review | null>(null);
	let active = true;
	onDestroy(() => (active = false));

	async function signOut() {
		busy = true;
		if ((await auth.logout()) && active) await goto(resolveAppPath('/login'));
		busy = false;
	}

	async function reviewDeletion() {
		const actorID = get(auth).user?.id ?? '';
		if (!actorID) return;
		busy = true;
		try {
			const [security, identities, { data: impact }] = await Promise.all([
				queryClient.fetchQuery(securityStatusQueryOptions(authQueryAPI)),
				queryClient.fetchQuery(oidcIdentitiesQueryOptions(authQueryAPI)),
				queryGET({
					signal: AbortSignal.timeout(20_000),
					fallback: m.load_failed_security(),
					request: (signal) => client.GET('/auth/account/deletion-impact', { signal })
				})
			]);
			if (!active || get(auth).user?.id !== actorID) return;
			review = {
				impact,
				hasPassword: security.user.password_usable,
				hasPasskey: (security.passkeys ?? []).length > 0,
				reauthProviderID: activeReauthProviderID(identities)
			};
			open = true;
		} catch (error) {
			if (active) showToast(toUserMessage(error, m.load_failed_security()), 'error');
		} finally {
			busy = false;
		}
	}

	async function deleted() {
		await goto(resolveAppPath('/account-deleted'));
		workspaceCtx.reset();
	}
</script>

{#if email}
	<div class="grid justify-items-center gap-1 border-t pt-4 text-center">
		<p class="max-w-full truncate text-xs text-muted-foreground">
			{m.postmovo_consent_signed_in_as({ email })}
		</p>
		<div class="flex flex-wrap justify-center gap-1">
			<Button variant="ghost" size="sm" disabled={busy} onclick={signOut}>
				{m.common_sign_out()}
			</Button>
			<Button
				variant="ghost"
				size="sm"
				class="text-destructive hover:text-destructive"
				disabled={busy}
				onclick={reviewDeletion}
			>
				{m.settings_delete_account()}
			</Button>
		</div>
	</div>
{/if}

{#if review}
	<DeleteAccountDialog bind:open {email} {...review} onDeleted={deleted} />
{/if}
