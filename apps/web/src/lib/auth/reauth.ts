import { m } from '#lib/paraglide/messages.js';
import { browser } from '$app/env';
import { client } from '#lib/api/client.ts';
import { type ApiProblem, apiProblem, toUserMessage, UserFacingError } from '#lib/errors.ts';
import { getPasskeyAssertion } from '#lib/auth/webauthn.ts';
import { authQueryKeys } from '@openpost/query-catalog';
import { queryClient } from '#lib/query/client.ts';
import { auth } from '#lib/stores/auth.ts';

const PENDING_ACTION_KEY = 'openpost_reauth_pending_action';
const GRANTS_KEY = 'openpost_reauth_grants';
const GRANT_MAX_AGE_MS = 5 * 60 * 1000;
let oidcReauthRequestSequence = 0;
let oidcIdentityLinkRequestSequence = 0;

interface StoredGrant {
	grant: string;
	expiresAt: number;
}
interface StoredGrants {
	[action: string]: StoredGrant;
}

type StoredGrantValue =
	| string
	| number
	| boolean
	| null
	| StoredGrantValue[]
	| { [key: string]: StoredGrantValue };

function grantFields(value: StoredGrantValue): { [key: string]: StoredGrantValue } | null {
	if (value === null || Array.isArray(value) || Object(value) !== value) return null;
	// SAFETY: The recursive JSON union and checks above establish a non-array object.
	return value as { [key: string]: StoredGrantValue };
}

function parseStoredGrants(value: StoredGrantValue): StoredGrants {
	const fields = grantFields(value);
	if (!fields) return {};
	const grants: StoredGrants = {};
	for (const [action, entry] of Object.entries(fields)) {
		const candidate = grantFields(entry);
		if (!candidate || String(candidate.grant) !== candidate.grant) continue;
		if (!Number.isFinite(candidate.expiresAt)) continue;
		grants[action] = {
			grant: String(candidate.grant),
			expiresAt: Number(candidate.expiresAt)
		};
	}
	return grants;
}

function readGrants(): StoredGrants {
	if (!browser) return {};
	try {
		const value: StoredGrantValue = JSON.parse(sessionStorage.getItem(GRANTS_KEY) ?? '{}');
		return parseStoredGrants(value);
	} catch {
		return {};
	}
}

function writeGrants(grants: StoredGrants) {
	if (!browser) return;
	sessionStorage.setItem(GRANTS_KEY, JSON.stringify(grants));
}

export function storeReauthGrant(action: string, grant: string) {
	if (!browser || !action || !grant) return;
	const grants = readGrants();
	grants[action] = { grant, expiresAt: Date.now() + GRANT_MAX_AGE_MS };
	writeGrants(grants);
	sessionStorage.removeItem(PENDING_ACTION_KEY);
}

export function captureWebReauthGrant() {
	if (!browser || !window.location.hash) return;
	const fragment = new URLSearchParams(window.location.hash.slice(1));
	const grant = fragment.get('reauth_grant');
	const action = sessionStorage.getItem(PENDING_ACTION_KEY);
	if (!grant || !action) return;
	storeReauthGrant(action, grant);
	fragment.delete('reauth_grant');
	const nextHash = fragment.toString();
	history.replaceState(
		history.state,
		'',
		`${window.location.pathname}${window.location.search}${nextHash ? `#${nextHash}` : ''}`
	);
}

export function takeReauthGrant(action: string): string {
	if (!browser) return '';
	captureWebReauthGrant();
	const grants = readGrants();
	const stored = grants[action];
	delete grants[action];
	writeGrants(grants);
	if (!stored || stored.expiresAt <= Date.now()) return '';
	return stored.grant;
}

/** A refusal in the app's own words. Only a wait is worth adding to them. */
function refusal(problem: ApiProblem, words: string): UserFacingError {
	return new UserFacingError(problem.status === 429 ? toUserMessage(problem, words) : words, {
		cause: problem
	});
}

/**
 * What to show when an action that a password, passkey or sign-in confirms failed.
 * A 401 after a typed password means that the password was wrong, not that the
 * session ended.
 */
export function confirmationFailure(problem: ApiProblem, typedPassword = ''): string {
	return problem.status === 401 && typedPassword
		? m.workspace_delete_password_incorrect()
		: toUserMessage(problem, m.settings_action_failed());
}

async function passkeyGrant(action: string): Promise<string> {
	const begin = await client.POST('/auth/reauth/passkey/options', { body: { action } });
	if (begin.error || !begin.data) {
		throw refusal(apiProblem(begin), m.reauth_passkey_start_failed());
	}
	const credential = await getPasskeyAssertion(begin.data.options);
	const { data, error, response } = await client.POST('/auth/reauth/passkey/verify', {
		body: { challenge_id: begin.data.challenge_id, credential }
	});
	if (error || !data?.grant) {
		throw refusal(apiProblem({ error, response }), m.reauth_passkey_failed());
	}
	return data.grant;
}

async function passwordGrant(action: string, password: string): Promise<string> {
	const { data, error, response } = await client.POST('/auth/reauth/password', {
		body: { action, password }
	});
	if (error || !data?.grant) {
		throw refusal(apiProblem({ error, response }), m.reauth_password_failed());
	}
	return data.grant;
}

async function openAuthorizationURL(url: string) {
	window.location.assign(url);
}

async function startOIDCReauth(
	action: string,
	providerID: string,
	callerIsCurrent: () => boolean
): Promise<void> {
	const identity = auth.captureIdentity();
	if (!identity) throw new UserFacingError(m.reauth_sign_in_to_verify());
	const requestSequence = ++oidcReauthRequestSequence;
	const returnPath = `${window.location.pathname}${window.location.search}`;
	const isCurrentRequest = () =>
		requestSequence === oidcReauthRequestSequence &&
		callerIsCurrent() &&
		auth.isIdentityCurrent(identity) &&
		`${window.location.pathname}${window.location.search}` === returnPath;
	sessionStorage.removeItem(PENDING_ACTION_KEY);
	const { data, error, response } = await client.POST('/auth/oidc/{provider_id}/reauth', {
		params: { path: { provider_id: providerID } },
		body: { action, return_path: returnPath, native: false }
	});
	if (!isCurrentRequest()) return;
	if (error || !data?.authorization_url) {
		throw refusal(apiProblem({ error, response }), m.reauth_identity_start_failed());
	}
	sessionStorage.setItem(PENDING_ACTION_KEY, action);
	if (!isCurrentRequest()) {
		if (sessionStorage.getItem(PENDING_ACTION_KEY) === action) {
			sessionStorage.removeItem(PENDING_ACTION_KEY);
		}
		return;
	}
	await openAuthorizationURL(data.authorization_url);
}

export async function startOIDCIdentityLink(
	providerID: string,
	reauthGrant: string,
	callerIsCurrent: () => boolean = () => true
): Promise<void> {
	const identity = auth.captureIdentity();
	if (!identity) throw new UserFacingError(m.reauth_sign_in_to_link());
	const requestSequence = ++oidcIdentityLinkRequestSequence;
	const returnPath = `${window.location.pathname}${window.location.search}`;
	const isCurrentRequest = () =>
		requestSequence === oidcIdentityLinkRequestSequence &&
		callerIsCurrent() &&
		auth.isIdentityCurrent(identity) &&
		`${window.location.pathname}${window.location.search}` === returnPath;
	const { data, error, response } = await client.POST('/auth/oidc/{provider_id}/link', {
		params: { path: { provider_id: providerID } },
		body: { reauth_grant: reauthGrant, return_path: returnPath, native: false }
	});
	if (!isCurrentRequest()) return;
	if (error || !data?.authorization_url) {
		throw refusal(apiProblem({ error, response }), m.reauth_identity_link_start_failed());
	}
	await openAuthorizationURL(data.authorization_url);
}

export async function acquireReauthGrant(
	action: string,
	options: {
		providerID?: string;
		hasPasskey?: boolean;
		password?: string;
		isCurrent?: () => boolean;
	}
): Promise<string | null> {
	const callerIsCurrent = options.isCurrent ?? (() => true);
	if (!callerIsCurrent()) return null;
	const identity = auth.captureIdentity();
	if (!identity) return null;
	const returned = takeReauthGrant(action);
	if (returned) {
		return callerIsCurrent() && auth.isIdentityCurrent(identity) ? returned : null;
	}
	if (options.password) {
		const grant = await passwordGrant(action, options.password);
		return callerIsCurrent() && auth.isIdentityCurrent(identity) ? grant : null;
	}
	if (options.hasPasskey) {
		const grant = await passkeyGrant(action);
		if (auth.isIdentityCurrent(identity)) {
			await queryClient.invalidateQueries({ queryKey: authQueryKeys.security(), exact: true });
		}
		return callerIsCurrent() && auth.isIdentityCurrent(identity) ? grant : null;
	}
	if (options.providerID) {
		await startOIDCReauth(action, options.providerID, callerIsCurrent);
		return null;
	}
	throw new UserFacingError(m.reauth_no_method());
}
