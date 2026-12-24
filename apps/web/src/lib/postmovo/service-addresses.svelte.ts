// The addresses people paste into an assistant or a script. PostMovo's MCP
// endpoint and its API have hosts of their own; an instance without them
// answers at /mcp and /api/v1 on the app's host.
import { createQuery } from '@tanstack/svelte-query';
import { apiBaseURL, mcpServerURL } from './home/guide.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

export function createMcpAddress() {
	const settings = createQuery(() => featureVisibilityQueryOptions());
	return {
		get current() {
			return mcpServerURL(settings.data?.mcp_url, globalThis.location.origin);
		}
	};
}

export function createApiAddress() {
	const settings = createQuery(() => featureVisibilityQueryOptions());
	return {
		get current() {
			return apiBaseURL(settings.data?.api_url, globalThis.location.origin);
		}
	};
}
