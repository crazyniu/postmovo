import { describe, expect, test } from 'vitest';
import { aiConnections, canWrite } from './connections.ts';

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

	test('tells assistants that write from those that only read', () => {
		expect(canWrite(token('Claude', 'mcp:full'))).toBe(true);
		expect(canWrite(token('Shop', 'posts:read posts:write'))).toBe(true);
		expect(canWrite(token('Cursor', 'mcp:read'))).toBe(false);
	});
});
