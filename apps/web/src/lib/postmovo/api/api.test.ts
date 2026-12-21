import { describe, expect, it } from 'vitest';
import {
	hasRoom,
	integrationTokens,
	personalKeys,
	redirectList,
	usagePercent,
	usageTone
} from './api.ts';

describe('Settings › API', () => {
	it('separates the keys a person made from the tokens assistants hold', () => {
		const tokens = [
			{ id: 'key', scope: 'api:write', status: 'active' },
			{ id: 'old', scope: 'cli:full', status: 'expired', client_id: '' },
			{ id: 'gone', scope: 'api:read', status: 'revoked' },
			{ id: 'claude', scope: 'mcp:full', status: 'active' },
			{ id: 'app', scope: 'api:read', status: 'active', client_id: 'op_app_1' },
			{ id: 'left', scope: 'mcp:read', status: 'revoked' }
		];
		expect(personalKeys(tokens).map((token) => token.id)).toEqual(['key', 'old']);
		expect(integrationTokens(tokens).map((token) => token.id)).toEqual(['claude', 'app']);
	});

	it('reads a request window as a bounded percentage with a tone', () => {
		expect(usagePercent(68, 30000)).toBe(0);
		expect(usagePercent(750, 1500)).toBe(50);
		expect(usagePercent(9000, 1500)).toBe(100);
		expect(usagePercent(5, 0)).toBe(0);
		expect(usageTone(100, 1500)).toBe('ok');
		expect(usageTone(1200, 1500)).toBe('near');
		expect(usageTone(1500, 1500)).toBe('full');
	});

	it('reads redirect URLs one per line without blanks or repeats', () => {
		expect(
			redirectList(' https://a.example/cb \r\n\nhttp://localhost:3000/cb\nhttps://a.example/cb')
		).toEqual(['https://a.example/cb', 'http://localhost:3000/cb']);
	});

	it('leaves room until the plan count is reached', () => {
		expect(hasRoom(0, 1)).toBe(true);
		expect(hasRoom(1, 1)).toBe(false);
		expect(hasRoom(40, undefined)).toBe(true);
	});
});
