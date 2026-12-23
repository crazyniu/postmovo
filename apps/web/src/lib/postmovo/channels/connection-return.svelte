<script lang="ts">
	// PostMovo fork: what a sign-in at a network brings back to Settings ›
	// Channels. The result arrives in the address: it is read once, taken out of
	// the address bar and shown as a notice, and a Zernio sign-in is finished here.
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '@openpost/ui/components/button';
	import type { AccountManagementFeedback } from '#lib/account-management.ts';
	import {
		accountConnectionHref,
		clearAccountManagementContinuation,
		interpretAccountManagementURL,
		presentAccountManagementFeedback
	} from '#lib/account-management-route.ts';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { invalidateAccountMutationDependencies } from '#lib/query/accounts.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	const authState = $derived($auth);
	// SvelteKit keeps page.url at the loaded URL during a shallow replacement.
	const currentURL = () => page.shallow?.url ?? page.url;

	let feedback = $state<AccountManagementFeedback | null>(null);
	let handledURL = '';
	let requestSequence = 0;
	let active = true;

	onDestroy(() => {
		active = false;
		requestSequence += 1;
	});

	$effect(() => {
		const url = currentURL();
		const href = `${url.pathname}${url.search}${url.hash}`;
		const actorID = authState.user?.id ?? '';
		if (!actorID) {
			requestSequence += 1;
			handledURL = '';
			return;
		}
		const handledKey = `${actorID}:${href}`;
		if (handledKey === handledURL) return;
		const sequence = ++requestSequence;
		handledURL = handledKey;
		untrack(() => void readReturn(new URL(url.href), actorID, sequence));
	});

	async function readReturn(url: URL, actorID: string, sequence: number) {
		const interpreted = interpretAccountManagementURL(url);
		const identity = auth.captureIdentity();
		const { cleanHref } = interpreted;
		const isCurrent = () => {
			const current = currentURL();
			return (
				active &&
				sequence === requestSequence &&
				auth.isIdentityCurrent(identity) &&
				!authState.sessionExpired &&
				`${current.pathname}${current.search}${current.hash}` === cleanHref
			);
		};
		feedback = presentAccountManagementFeedback(interpreted.feedback);
		if (cleanHref !== `${url.pathname}${url.search}${url.hash}`) {
			handledURL = `${actorID}:${cleanHref}`;
			await goto(resolveAppPath(cleanHref), { shallow: true, replace: true });
		}
		if (!isCurrent()) return;
		if (interpreted.zernioState !== undefined) {
			clearAccountManagementContinuation();
			if (interpreted.zernioState) await completeZernio(interpreted.zernioState, isCurrent);
			return;
		}
		const { workspaceID } = interpreted;
		if (!workspaceID || workspaceCtx.currentWorkspace?.id === workspaceID) return;
		try {
			await workspaceCtx.initialize(workspaceID, { selectionIsCurrent: isCurrent });
		} catch (error) {
			if (isCurrent()) console.error('Failed to restore OAuth workspace:', error);
		}
	}

	async function completeZernio(state: string, isCurrent: () => boolean) {
		feedback = { tone: 'info', message: m.accounts_callback_finishing() };
		try {
			for (let attempt = 0; attempt < 3; attempt++) {
				if (attempt) await new Promise((resolve) => setTimeout(resolve, 1000 * attempt));
				if (!isCurrent()) return;
				const { data, error, response } = await client.POST('/accounts/zernio/complete', {
					body: { state },
					cache: 'no-store'
				});
				if (!isCurrent()) return;
				if (response.status === 409 && error?.code === 'zernio_pending') continue;
				if (error?.code === 'social_account_limit') {
					feedback = { tone: 'error', message: m.accounts_oauth_account_save_failed() };
					return;
				}
				if (error || !data?.workspace_id || !data.account_ids?.length) throw new Error();
				const workspaceID = data.workspace_id;
				await invalidateAccountMutationDependencies(queryClient, workspaceID);
				if (!isCurrent()) return;
				if (workspaceCtx.currentWorkspace?.id !== workspaceID) {
					await workspaceCtx.initialize(workspaceID, { selectionIsCurrent: isCurrent });
				}
				if (!isCurrent()) return;
				if (workspaceCtx.currentWorkspace?.id !== workspaceID) throw new Error();
				ui.refreshWorkspaceSetup();
				feedback = { tone: 'success', message: m.accounts_zernio_connect_success() };
				if (data.open_fresh_composer) {
					await goto(resolveAppPath(accountConnectionHref(data)), { replace: true });
				}
				return;
			}
			feedback = {
				tone: 'warning',
				message: m.accounts_zernio_connect_pending(),
				retry: () => {
					if (isCurrent()) void completeZernio(state, isCurrent);
				}
			};
		} catch {
			if (isCurrent()) feedback = { tone: 'error', message: m.accounts_zernio_connect_failed() };
		}
	}
</script>

{#if feedback}
	<div class="mb-6">
		<InlineNotice
			tone={feedback.tone}
			message={feedback.message}
			class="[overflow-wrap:anywhere]"
			dismissLabel={m.common_dismiss()}
			onDismiss={() => (feedback = null)}
		>
			{#snippet actions()}
				{#if feedback?.retry}
					<Button variant="outline" size="sm" onclick={feedback.retry}>{m.common_retry()}</Button>
				{/if}
			{/snippet}
		</InlineNotice>
	</div>
{/if}
