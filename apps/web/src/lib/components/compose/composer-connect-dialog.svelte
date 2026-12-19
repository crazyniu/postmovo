<script lang="ts">
	// Connects an account without leaving the composer. Credential providers
	// finish in place and hand back the new account IDs; OAuth providers leave
	// for the provider and the draft is already saved (and kept on this device).
	import * as Dialog from '@openpost/ui/components/dialog';
	import AccountManagement from '#lib/components/account-management.svelte';
	import RequestChannel from '#lib/postmovo/channels/request-channel.svelte';
	import type { AccountManagementContinuation } from '#lib/account-management.ts';
	import { rememberAccountManagementContinuation } from '#lib/account-management-route.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { goto } from '$app/navigation';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(false),
		onConnected,
		platform = ''
	}: {
		open?: boolean;
		onConnected: (accountIDs: string[]) => void;
		/** Starts connecting this platform at once, to refresh a channel's connection. */
		platform?: string;
	} = $props();

	const links = {
		createWorkspaceHref: '/',
		billingHref: '/settings?tab=plan',
		mastodonCallbackHref: '/accounts/mastodon/callback',
		pixelfedCallbackHref: '/accounts/pixelfed/callback'
	};

	// The network's sign-in opens once this dialog has taken focus; opened any
	// earlier, the dialog's own focus would close it again.
	let focused = $state(false);
	$effect(() => {
		if (!open) focused = false;
	});

	function continueConnection(continuation: AccountManagementContinuation) {
		rememberAccountManagementContinuation(continuation);
		if (continuation.kind === 'external-oauth') {
			window.location.assign(continuation.url);
			return;
		}
		void goto(resolveAppPath(continuation.href));
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		class="sm:max-w-2xl"
		data-testid="composer-connect-dialog"
		onOpenAutoFocus={() => (focused = true)}
	>
		<Dialog.Header>
			<Dialog.Title>{m.common_connect_an_account()}</Dialog.Title>
		</Dialog.Header>
		<AccountManagement
			connectOnly
			workspace={workspaceCtx.currentWorkspace}
			workspaces={workspaceCtx.workspaces}
			{links}
			onContinue={continueConnection}
			onAccountsChanged={() => ui.refreshWorkspaceSetup()}
			startPlatform={focused ? platform : ''}
			onConnected={(accountIDs) => {
				open = false;
				onConnected(accountIDs);
			}}
		/>
		<RequestChannel />
	</Dialog.Content>
</Dialog.Root>
