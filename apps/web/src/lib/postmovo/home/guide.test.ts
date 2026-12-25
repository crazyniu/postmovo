import { describe, expect, it } from 'vitest';
import { apiBaseURL, mcpServerURL } from './guide.ts';

const origin = 'https://app.example.test';

describe('home guide', () => {
	it('builds this instance’s addresses from its origin', () => {
		expect(mcpServerURL(undefined, origin)).toBe('https://app.example.test/mcp');
		expect(mcpServerURL('https://mcp.example.test', origin)).toBe('https://mcp.example.test');
		expect(apiBaseURL(undefined, origin)).toBe('https://app.example.test/api/v1');
		expect(apiBaseURL('https://api.example.test/v1', origin)).toBe('https://api.example.test/v1');
	});
});
