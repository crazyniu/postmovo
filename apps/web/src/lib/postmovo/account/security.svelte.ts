// What proves who someone is before a sensitive change: their password, or a
// passkey or linked account when they have none.
import { createQuery } from '@tanstack/svelte-query';
import {
	authQueryKeys,
	oidcIdentitiesQueryOptions,
	securityStatusQueryOptions
} from '@openpost/query-catalog';
import { onDestroy } from 'svelte';
import { acquireReauthGrant, confirmationFailure } from '#lib/auth/reauth.ts';
import { apiProblem, toUserMessage, UserFacingError } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { authQueryAPI } from '#lib/query/auth.ts';
import { queryClient } from '#lib/query/client.ts';
import { activeReauthProviderID, type SecurityStatus } from '#lib/settings/settings-data.ts';
import { auth } from '#lib/stores/auth.ts';

/** Tells whether the person who began a change is still the one signed in. */
export type SamePerson = () => boolean;

export type Security = ReturnType<typeof createSecurity>;

export function createSecurity() {
	const statusQuery = createQuery(() => securityStatusQueryOptions(authQueryAPI));
	const identitiesQuery = createQuery(() => oidcIdentitiesQueryOptions(authQueryAPI));
	let shown = true;
	onDestroy(() => (shown = false));

	const hasPassword = $derived(statusQuery.data?.user.password_usable ?? false);
	const passkeys = $derived(statusQuery.data?.passkeys ?? []);
	const identities = $derived(identitiesQuery.data ?? []);
	const providerID = $derived(activeReauthProviderID(identities));
	// Both are read every time: a query tells only about what was read of it.
	const reads = $derived(
		[statusQuery, identitiesQuery].map(({ isPending, data, error }) => ({
			pending: isPending,
			loaded: data !== undefined,
			error
		}))
	);
	const failed = $derived(reads.find(({ error }) => error)?.error);

	return {
		get status() {
			return statusQuery.data;
		},
		get identities() {
			return identities;
		},
		get passkeys() {
			return passkeys;
		},
		get hasPassword() {
			return hasPassword;
		},
		get providerID() {
			return providerID;
		},
		get loading() {
			return reads.some(({ pending }) => pending);
		},
		get ready() {
			return reads.every(({ loaded }) => loaded);
		},
		get error() {
			return failed ? toUserMessage(failed, m.settings_action_failed()) : '';
		},
		retry() {
			void statusQuery.refetch();
			void identitiesQuery.refetch();
		},
		/** Whether what was typed is enough to go on. */
		canConfirm(password: string) {
			return hasPassword ? password !== '' : passkeys.length > 0 || Boolean(providerID);
		},
		begin(): SamePerson {
			const identity = auth.captureIdentity();
			return () => auth.isIdentityCurrent(identity);
		},
		/**
		 * The server's permission for one action, or null when the person left or
		 * goes to another site to prove who they are. Those changes that take the
		 * password itself need none for a person who has one.
		 */
		permission(action: string, samePerson: SamePerson, password = '') {
			return acquireReauthGrant(action, {
				password: hasPassword ? password : '',
				providerID,
				hasPasskey: passkeys.length > 0,
				isCurrent: () => shown && samePerson()
			});
		},
		async permissionWithoutPassword(action: string, samePerson: SamePerson) {
			return hasPassword ? '' : await this.permission(action, samePerson);
		},
		/** Takes over the state the server answered a change with. */
		update(status: SecurityStatus) {
			queryClient.setQueryData(authQueryKeys.security(), status);
		}
	};
}

type Answer<T> = { data?: T; error?: unknown; response: Response };

/** The answer to a confirmed change; a refusal is thrown in the app's words. */
export function answered<T>(answer: Answer<T>, typedPassword = ''): T {
	if (answer.error !== undefined || answer.data === undefined) {
		const problem = apiProblem(answer);
		throw new UserFacingError(confirmationFailure(problem, typedPassword), { cause: problem });
	}
	return answer.data;
}
