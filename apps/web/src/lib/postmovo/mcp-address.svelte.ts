// The address people paste into an assistant. PostMovo's MCP endpoint has a
// host of its own; an instance without one answers at /mcp on the app's host.
import { createQuery } from '@tanstack/svelte-query';
import { mcpServerURL } from './home/guide.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

export function createMcpAddress() {
	const settings = createQuery(() => featureVisibilityQueryOptions());
	return {
		get current() {
			return mcpServerURL(settings.data?.mcp_url, globalThis.location.origin);
		}
	};
}
