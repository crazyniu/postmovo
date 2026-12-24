<script lang="ts">
	// PostMovo fork: what a sign-in at a network brings back to Settings ›
	// Channels. The result arrives in the address: it is read once, taken out of
	// the address bar and shown as a notice.
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { AccountManagementFeedback } from '#lib/account-management.ts';
	import {
		interpretAccountManagementURL,
		presentAccountManagementFeedback
	} from '#lib/account-management-route.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { auth } from '#lib/stores/auth.ts';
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
		const { workspaceID } = interpreted;
		if (!workspaceID || workspaceCtx.currentWorkspace?.id === workspaceID) return;
		try {
			await workspaceCtx.initialize(workspaceID, { selectionIsCurrent: isCurrent });
		} catch (error) {
			if (isCurrent()) console.error('Failed to restore OAuth workspace:', error);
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
		/>
	</div>
{/if}
