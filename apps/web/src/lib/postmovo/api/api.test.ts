import { describe, expect, it } from 'vitest';
import { filterKeys, hasRoom, integrationTokens, personalKeys, redirectList } from './api.ts';

describe('API keys', () => {
	it('separates the keys a person made from the tokens assistants hold', () => {
		const tokens = [
			{ id: 'key', scope: 'api:write', status: 'active' },
			{ id: 'old', scope: 'cli:full', status: 'expired', client_id: '' },
			{ id: 'gone', scope: 'api:read', status: 'revoked' },
			{ id: 'claude', scope: 'mcp:full', status: 'active' },
			{ id: 'app', scope: 'api:read', status: 'active', client_id: 'op_app_1' },
			{ id: 'left', scope: 'mcp:read', status: 'revoked' }
		];
		expect(personalKeys(tokens).map((token) => token.id)).toEqual(['key', 'old', 'gone']);
		expect(integrationTokens(tokens).map((token) => token.id)).toEqual(['claude', 'app']);
	});

	it('leaves the keys that match the search, the state and the permission', () => {
		const keys = [
			{ name: 'Promo scheduler', token_prefix: 'op_4f92', scope: 'api:write', status: 'active' },
			{ name: 'Reports', token_prefix: 'op_f911', scope: 'api:read', status: 'expired' },
			{ name: 'Old laptop', token_prefix: 'op_01aa', scope: 'cli:full', status: 'revoked' }
		];
		const found = (filter: Partial<Parameters<typeof filterKeys>[1]>) =>
			filterKeys(keys, { search: '', status: '', scope: '', ...filter }).map((key) => key.name);
		expect(found({})).toEqual(['Promo scheduler', 'Reports']);
		expect(found({ search: ' PROMO ' })).toEqual(['Promo scheduler']);
		expect(found({ search: 'f911' })).toEqual(['Reports']);
		expect(found({ status: 'expired' })).toEqual(['Reports']);
		expect(found({ status: 'revoked' })).toEqual(['Old laptop']);
		expect(found({ scope: 'api:write' })).toEqual(['Promo scheduler']);
		expect(found({ scope: 'api:write', status: 'expired' })).toEqual([]);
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
