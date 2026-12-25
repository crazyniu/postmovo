// What the API keys page shows that is not markup: which tokens are the
// person's keys and which belong to a connected assistant or app, what the
// toolbar leaves of them, and how a typed list of redirect URLs is read.

import { m } from '#lib/paraglide/messages.js';
import type { APITokenSummary } from '#lib/settings/settings-data.ts';

type Token = { client_id?: string; scope: string; status: string };

// An assistant that signed in over MCP holds a token with an `mcp:` scope; an
// app holds one issued to its client. Neither counts toward the plan's keys.
function heldByIntegration(token: Token): boolean {
	return Boolean(token.client_id) || token.scope.startsWith('mcp:');
}

/** A key as the page lists it: the person's own, or one a member made. */
export type ListedKey = APITokenSummary & { user_id?: string; owner_name?: string };

/** Keys the person made themselves, the revoked ones too. */
export function personalKeys<T extends Token>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => !heldByIntegration(token));
}

/** Tokens an assistant or app holds after the person approved it. */
export function integrationTokens<T extends Token>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => heldByIntegration(token) && token.status === 'active');
}

export interface KeyFilter {
	search: string;
	/** '' shows working keys and expired ones; revoked ones only when asked for. */
	status: '' | APITokenSummary['status'];
	/** '' shows every permission. */
	scope: string;
}

/** The keys the toolbar leaves; the search reads a key's name and its start. */
export function filterKeys<T extends Token & { name: string; token_prefix: string }>(
	keys: readonly T[],
	{ search, status, scope }: KeyFilter
): T[] {
	const wanted = search.trim().toLocaleLowerCase();
	return keys.filter(
		(key) =>
			(status ? key.status === status : key.status !== 'revoked') &&
			(!scope || key.scope === scope) &&
			(key.name.toLocaleLowerCase().includes(wanted) ||
				key.token_prefix.toLocaleLowerCase().includes(wanted))
	);
}

const keyStates = {
	active: { label: m.workflows_active, tone: 'success' },
	expired: { label: m.settings_token_status_expired, tone: 'warning' },
	revoked: { label: m.postmovo_api_revoked, tone: 'secondary' }
} as const;

export function keyState(status: APITokenSummary['status']) {
	const { label, tone } = keyStates[status];
	return { label: label(), tone };
}

/** One redirect URL per line: outer spaces, empty lines and repeats are dropped. */
export function redirectList(text: string): string[] {
	const seen = new Set<string>();
	for (const line of text.split(/\r?\n/)) {
		const url = line.trim();
		if (url) seen.add(url);
	}
	return [...seen];
}

/** Whether a plan count (keys or clients) leaves room for one more. */
export function hasRoom(used: number, limit: number | undefined): boolean {
	return limit === undefined || used < limit;
}
