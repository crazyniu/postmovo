import { describe, expect, it } from 'vitest';
import {
	agentGuideURL,
	apiBaseURL,
	firstCall,
	isCallLanguage,
	isManualAgent,
	manualInstall,
	mcpServerURL
} from './guide.ts';

const origin = 'https://app.example.test';

describe('home guide', () => {
	it('builds this instance’s addresses from its origin', () => {
		expect(mcpServerURL(undefined, origin)).toBe('https://app.example.test/mcp');
		expect(mcpServerURL('https://mcp.example.test', origin)).toBe('https://mcp.example.test');
		expect(apiBaseURL(undefined, origin)).toBe('https://app.example.test/api/v1');
		expect(apiBaseURL('https://api.example.test/v1', origin)).toBe('https://api.example.test/v1');
		expect(agentGuideURL('chatgpt')).toBe('https://postmovo.com/agents/chatgpt');
	});

	it('gives each coding agent its own setup', () => {
		const server = mcpServerURL(undefined, origin);
		expect(manualInstall('claude-code', server)).toBe(
			'claude mcp add --transport http postmovo https://app.example.test/mcp'
		);
		expect(manualInstall('codex', server)).toBe(
			'[mcp_servers.postmovo]\nurl = "https://app.example.test/mcp"'
		);
		expect(JSON.parse(manualInstall('cursor', server))).toEqual({
			mcpServers: { postmovo: { url: server, auth: { CLIENT_ID: 'Cursor' } } }
		});
		expect(JSON.parse(manualInstall('vs-code', server))).toEqual({
			servers: { postmovo: { type: 'http', url: server } }
		});
	});

	it('reads the key from the environment in every first call', () => {
		const base = apiBaseURL(undefined, origin);
		for (const language of ['node', 'python', 'curl'] as const) {
			const call = firstCall(language, base);
			expect(call).toContain('https://app.example.test/api/v1/workspaces');
			expect(call).toContain('POSTMOVO_TOKEN');
			expect(call).toContain('Bearer');
		}
	});

	it('accepts only the agents and languages it knows', () => {
		expect(isManualAgent('cursor')).toBe(true);
		expect(isManualAgent('emacs')).toBe(false);
		expect(isCallLanguage('python')).toBe(true);
		expect(isCallLanguage('ruby')).toBe(false);
	});
});
