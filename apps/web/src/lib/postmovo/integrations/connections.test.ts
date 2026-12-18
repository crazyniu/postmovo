import { describe, expect, test } from 'vitest';
import { aiConnections, claudeCodeCommand, isClaudeConnection } from './connections.ts';

const token = (id: string, name: string, scope: string, status = 'active') => ({
	id,
	name,
	scope,
	status
});

describe('AI connections', () => {
	test('are the active MCP tokens only', () => {
		const tokens = [
			token('a', 'Claude', 'mcp:full'),
			token('b', 'n8n', 'api:write'),
			token('c', 'Claude Code', 'mcp:read', 'revoked'),
			token('d', 'Cursor', 'mcp:read')
		];
		expect(aiConnections(tokens).map((item) => item.id)).toEqual(['a', 'd']);
	});

	test('recognises Claude clients by name', () => {
		expect(isClaudeConnection(token('a', 'Claude Code', 'mcp:full'))).toBe(true);
		expect(isClaudeConnection(token('b', 'ClaudeBot clone', 'mcp:full'))).toBe(false);
		expect(isClaudeConnection(token('c', 'Cursor', 'mcp:full'))).toBe(false);
	});

	test('builds the Claude Code command for this server', () => {
		expect(claudeCodeCommand('https://app.postmovo.com/mcp')).toBe(
			'claude mcp add --transport http postmovo https://app.postmovo.com/mcp'
		);
	});
});
