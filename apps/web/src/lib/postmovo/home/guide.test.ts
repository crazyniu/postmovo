import { describe, expect, it } from 'vitest';
import {
	agentGuideURL,
	apiBaseURL,
	assistantPrompt,
	chatAgents,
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
			mcpServers: { postmovo: { url: server } }
		});
		expect(JSON.parse(manualInstall('vs-code', server))).toEqual({
			servers: { postmovo: { type: 'http', url: server } }
		});
	});

	it('gives an assistant the guide it can read and the server’s address', () => {
		const prompt = assistantPrompt(chatAgents[1], 'https://mcp.example.test');
		expect(prompt).toContain('https://postmovo.com/agents/chatgpt.md');
		expect(prompt).toContain('https://mcp.example.test');
	});
});
