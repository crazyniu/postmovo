// PostMovo fork: AI assistants sign in over MCP OAuth, which issues a token
// named after the client, with an `mcp:` scope.
type Token = { name: string; scope: string };

export function aiConnections<T extends Token & { status: string }>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => token.scope.startsWith('mcp:') && token.status === 'active');
}

export function isClaudeConnection(token: Token): boolean {
	return /^claude\b/i.test(token.name.trim());
}

/** Whether a connection may change things; the others only read. */
export function canWrite(token: Token): boolean {
	return token.scope.split(/\s+/).some((scope) => /:(full|write)$/.test(scope));
}

export function claudeCodeCommand(serverURL: string): string {
	return `claude mcp add --transport http postmovo ${serverURL}`;
}
