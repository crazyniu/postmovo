import { describe, expect, test } from 'vitest';
import { aiConnections, canWrite, claudeCodeCommand, isClaudeConnection } from './connections.ts';

const token = (name: string, scope: string, status = 'active') => ({ name, scope, status });

describe('connections', () => {
	test('counts the active MCP tokens as assistants', () => {
		const tokens = [
			token('Claude', 'mcp:full'),
			token('n8n', 'api:write'),
			token('Claude Code', 'mcp:read', 'revoked'),
			token('Cursor', 'mcp:read')
		];
		expect(aiConnections(tokens).map((item) => item.name)).toEqual(['Claude', 'Cursor']);
	});

	test('recognises Claude clients by name', () => {
		expect(isClaudeConnection(token('Claude Code', 'mcp:full'))).toBe(true);
		expect(isClaudeConnection(token('ClaudeBot clone', 'mcp:full'))).toBe(false);
		expect(isClaudeConnection(token('Cursor', 'mcp:full'))).toBe(false);
	});

	test('tells assistants that write from those that only read', () => {
		expect(canWrite(token('Claude', 'mcp:full'))).toBe(true);
		expect(canWrite(token('Shop', 'posts:read posts:write'))).toBe(true);
		expect(canWrite(token('Cursor', 'mcp:read'))).toBe(false);
	});

	test('builds the Claude Code command for this server', () => {
		expect(claudeCodeCommand('https://mcp.postmovo.com')).toBe(
			'claude mcp add --transport http postmovo https://mcp.postmovo.com'
		);
	});
});
