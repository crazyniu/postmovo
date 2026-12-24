// PostMovo fork: the facts behind Home's first steps. Every address is one the
// public site or this instance really serves; nothing here names a package or
// a command PostMovo does not offer.

import { m } from '#lib/paraglide/messages.js';

/** Every agent PostMovo works with, for people. */
export const agentsPageURL = 'https://postmovo.com/agents';

// The page an agent reads to set PostMovo up by itself.
export const agentsGuideURL = `${agentsPageURL}.md`;
// The docs index written for coding agents.
export const docsIndexURL = 'https://postmovo.com/docs/llms.txt';

// The endpoint's own host where the instance has one (`mcp_url` of the feature visibility read).
export function mcpServerURL(ownHost: string | undefined, origin: string): string {
	return ownHost || `${origin}/mcp`;
}

// Its version is the first part of the path there (`api_url` of the same read).
export function apiBaseURL(ownHost: string | undefined, origin: string): string {
	return ownHost || `${origin}/api/v1`;
}

// Assistants a person talks to. Each has a setup guide on the public site.
export const chatAgents = [
	{ id: 'claude', name: 'Claude' },
	{ id: 'chatgpt', name: 'ChatGPT' },
	{ id: 'grok', name: 'Grok' },
	{ id: 'perplexity', name: 'Perplexity' },
	{ id: 'openclaw', name: 'OpenClaw' }
] as const;
export type ChatAgent = (typeof chatAgents)[number];

export function agentGuideURL(id: string): string {
	return `${agentsPageURL}/${id}`;
}

/** What to paste into an assistant so that it explains its own setup. */
export function assistantPrompt(agent: ChatAgent, server: string): string {
	return m.postmovo_home_agent_prompt({
		agent: agent.name,
		guide: `${agentGuideURL(agent.id)}.md`,
		server
	});
}

// Coding agents set up by hand: one command, or a few lines in a config file.
export const manualAgents = [
	{ id: 'claude-code', name: 'Claude Code' },
	{ id: 'codex', name: 'Codex' },
	{ id: 'cursor', name: 'Cursor' },
	{ id: 'vs-code', name: 'VS Code' }
] as const;
export type ManualAgentID = (typeof manualAgents)[number]['id'];

// What to paste for one agent. The server is always named `postmovo`.
export function manualInstall(agent: ManualAgentID, serverURL: string): string {
	switch (agent) {
		case 'claude-code':
			return `claude mcp add --transport http postmovo ${serverURL}`;
		case 'codex':
			return `[mcp_servers.postmovo]\nurl = "${serverURL}"`;
		case 'cursor':
			return JSON.stringify({ mcpServers: { postmovo: { url: serverURL } } }, null, 2);
		case 'vs-code':
			return JSON.stringify({ servers: { postmovo: { type: 'http', url: serverURL } } }, null, 2);
	}
}
