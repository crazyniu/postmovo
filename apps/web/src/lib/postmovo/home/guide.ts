// PostMovo fork: the facts behind Home's guide. Every address is one the
// public site or this instance really serves; nothing here names a package or
// a command PostMovo does not offer.

const agentsSite = 'https://postmovo.com/agents';

// The page an agent reads to set PostMovo up by itself.
export const agentsGuideURL = `${agentsSite}.md`;
// The docs index written for coding agents.
export const docsIndexURL = 'https://postmovo.com/docs/llms.txt';
export const apiReferenceURL = 'https://postmovo.com/docs/api-reference';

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
	return `${agentsSite}/${id}`;
}

// Coding agents set up by hand: one command, or a few lines in a config file.
export const manualAgents = [
	{ id: 'claude-code', name: 'Claude Code' },
	{ id: 'codex', name: 'Codex' },
	{ id: 'cursor', name: 'Cursor' },
	{ id: 'vs-code', name: 'VS Code' }
] as const;
export type ManualAgentID = (typeof manualAgents)[number]['id'];

export function isManualAgent(value: string): value is ManualAgentID {
	return manualAgents.some((agent) => agent.id === value);
}

// What to paste for one agent. The server is always named `postmovo`.
export function manualInstall(agent: ManualAgentID, serverURL: string): string {
	switch (agent) {
		case 'claude-code':
			return `claude mcp add --transport http postmovo ${serverURL}`;
		case 'codex':
			return `[mcp_servers.postmovo]\nurl = "${serverURL}"`;
		case 'cursor':
			// PostMovo has no dynamic client registration, so Cursor needs a client name.
			return JSON.stringify(
				{ mcpServers: { postmovo: { url: serverURL, auth: { CLIENT_ID: 'Cursor' } } } },
				null,
				2
			);
		case 'vs-code':
			return JSON.stringify({ servers: { postmovo: { type: 'http', url: serverURL } } }, null, 2);
	}
}

export const callLanguages = [
	{ id: 'node', name: 'Node' },
	{ id: 'python', name: 'Python' },
	{ id: 'curl', name: 'cURL' }
] as const;
export type CallLanguage = (typeof callLanguages)[number]['id'];

export function isCallLanguage(value: string): value is CallLanguage {
	return callLanguages.some((language) => language.id === value);
}

// A first request that changes nothing: it lists the caller's workspaces. The
// key is read from the environment so it never lands in a file.
export function firstCall(language: CallLanguage, apiBase: string): string {
	const url = `${apiBase}/workspaces`;
	switch (language) {
		case 'node':
			return [
				`const response = await fetch('${url}', {`,
				'  headers: { Authorization: `Bearer ${process.env.POSTMOVO_TOKEN}` }',
				'});',
				'console.log(await response.json());'
			].join('\n');
		case 'python':
			return [
				'import json, os, urllib.request',
				'',
				'request = urllib.request.Request(',
				`    '${url}',`,
				`    headers={'Authorization': 'Bearer ' + os.environ['POSTMOVO_TOKEN']},`,
				')',
				'print(json.load(urllib.request.urlopen(request)))'
			].join('\n');
		case 'curl':
			return [`curl ${url} \\`, '  -H "Authorization: Bearer $POSTMOVO_TOKEN"'].join('\n');
	}
}
