// PostMovo fork: AI assistants sign in over MCP OAuth, which issues an API
// token named after the client with an `mcp:` scope. Those tokens are the
// workspace's AI connections; other tokens are API keys.
type Token = { id: string; name: string; scope: string; status: string };

export function aiConnections<T extends Token>(tokens: readonly T[]): T[] {
	return tokens.filter((token) => token.scope.startsWith('mcp:') && token.status === 'active');
}

export function isClaudeConnection(token: Token): boolean {
	return /^claude\b/i.test(token.name.trim());
}

export function claudeCodeCommand(serverURL: string): string {
	return `claude mcp add --transport http postmovo ${serverURL}`;
}
