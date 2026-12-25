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
