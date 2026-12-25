<script lang="ts">
	// PostMovo fork: choosing a network and signing in to it, in the connect
	// dialog and in the pages of a workspace without a channel. Networks that ask
	// for a key finish in place; the others leave for their own sign-in.
	import { goto } from '$app/navigation';
	import type { SocialAccount } from '#lib/api/client.ts';
	import type { AccountManagementContinuation } from '#lib/account-management.ts';
	import { rememberAccountManagementContinuation } from '#lib/account-management-route.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import AccountManagement from '#lib/components/account-management.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { rememberConnectDraft } from './connect-draft.ts';

	let {
		onConnected,
		firstChannel = false,
		reconnecting,
		starting,
		onCancel,
		draftId = ''
	}: {
		onConnected: (accountIDs: string[]) => void;
		/** The workspace has no channel yet, so the networks are fewer and calmer. */
		firstChannel?: boolean;
		/** Signs this account in again, straight at its network. */
		reconnecting?: SocialAccount;
		/** The network whose sign-in opens at once, over the others. */
		starting?: string;
		/** That sign-in was closed before it finished. */
		onCancel?: () => void;
		/** The draft to come back to after a sign-in elsewhere. */
		draftId?: string;
	} = $props();

	const links = {
		billingHref: '/settings?tab=plan',
		mastodonCallbackHref: '/accounts/mastodon/callback',
		pixelfedCallbackHref: '/accounts/pixelfed/callback'
	};

	function continueConnection(continuation: AccountManagementContinuation) {
		rememberAccountManagementContinuation(continuation);
		rememberConnectDraft(draftId);
		if (continuation.kind === 'external-oauth') {
			window.location.assign(continuation.url);
			return;
		}
		void goto(resolveAppPath(continuation.href));
	}
</script>

<AccountManagement
	workspace={workspaceCtx.currentWorkspace}
	{links}
	{firstChannel}
	{reconnecting}
	{starting}
	{onCancel}
	onContinue={continueConnection}
	{onConnected}
/>
