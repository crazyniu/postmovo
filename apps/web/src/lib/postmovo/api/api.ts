// PostMovo fork: what Settings › API shows that is not markup — which tokens
// are the person's keys and which belong to a connected assistant or app, how
// full a request window is, and how a typed list of redirect URLs is read.

type Token = { client_id?: string; scope: string; status: string };

// An assistant that signed in over MCP holds a token with an `mcp:` scope; an
// app holds one issued to its client. Neither counts toward the plan's keys.
function heldByIntegration(token: Token): boolean {
	return Boolean(token.client_id) || token.scope.startsWith('mcp:');
}

/** Keys the person made themselves, still listed: active or expired. */
export function personalKeys<T extends Token>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => !heldByIntegration(token) && token.status !== 'revoked');
}

/** Tokens an assistant or app holds after the person approved it. */
export function integrationTokens<T extends Token>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => heldByIntegration(token) && token.status === 'active');
}

export type UsageTone = 'ok' | 'near' | 'full';

/** How much of a request window is used, as a whole percentage from 0 to 100. */
export function usagePercent(used: number, limit: number): number {
	if (limit <= 0) return 0;
	return Math.min(100, Math.max(0, Math.round((used / limit) * 100)));
}

/** Near from 80% of the window; full when no request is left. */
export function usageTone(used: number, limit: number): UsageTone {
	if (limit > 0 && used >= limit) return 'full';
	return usagePercent(used, limit) >= 80 ? 'near' : 'ok';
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
