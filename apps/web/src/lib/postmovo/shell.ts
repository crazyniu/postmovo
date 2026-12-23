// PostMovo fork: reads and lists for the Buffer-style sidebar.
import { client, type SocialAccount } from '#lib/api/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { m } from '#lib/paraglide/messages.js';

// A channel must be reconnected when it was disconnected, or when it is still
// connected but its sign-in stopped working (expired or revoked).
export function channelNeedsReconnect(
	channel: Pick<SocialAccount, 'is_active' | 'needs_reconnect'>
): boolean {
	return !channel.is_active || channel.needs_reconnect === true;
}

const refreshPolicy = { staleTime: 30_000, refetchOnWindowFocus: true } as const;

export function channelQueueCountsQueryOptions(workspaceId: string) {
	return {
		...refreshPolicy,
		queryKey: ['postmovo', 'channel-queue-counts', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_load_failed_queue(),
				request: (requestSignal) =>
					client.GET('/posting-schedules/channel-queue-counts', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.items;
		}
	};
}

// Channels whose queue is paused (Buffer's Pause queue).
export function queuePausesQueryOptions(workspaceId: string) {
	return {
		...refreshPolicy,
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'queue-pauses', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_load_failed_queue(),
				request: (requestSignal) =>
					client.GET('/posting-schedules/queue-pauses', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.items;
		}
	};
}

// What this instance cannot serve (`links` without a link host, `link_domains`
// without a target for customers' own domains, `stock_media` without a provider
// key) and the MCP endpoint's address.
export function featureVisibilityQueryOptions() {
	return {
		staleTime: 5 * 60_000,
		queryKey: ['postmovo', 'feature-visibility'] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_features(),
				request: (requestSignal) => client.GET('/feature-visibility', { signal: requestSignal })
			});
			return data;
		}
	};
}

const suggestedPlatforms = [
	'instagram',
	'facebook',
	'tiktok',
	'youtube',
	'x',
	'linkedin',
	'threads',
	'pinterest',
	'bluesky',
	'mastodon',
	'discord',
	'tumblr'
];

// A few networks the workspace has not connected yet and can connect now,
// as Buffer suggests them.
export function suggestedChannelPlatforms(
	connected: readonly string[],
	connectable: readonly string[],
	limit = 4
): string[] {
	const have = new Set(connected);
	const open = new Set(connectable);
	return suggestedPlatforms
		.filter((platform) => open.has(platform) && !have.has(platform))
		.slice(0, limit);
}

export const createPath = '/create';
const communityPath = '/community';
const insightsPath = '/insights';
const channelsPath = '/settings?tab=channels';
// Addresses of upstream pages that PostMovo removed, and where an old bookmark
// lands instead of a missing page.
const removedRoutes = new Map<string, string>([
	['/ideate', createPath],
	['/inbox', communityPath],
	['/analytics', insightsPath],
	['/accounts', channelsPath],
	['/studio', '/publications'],
	['/image-editor', '/publications'],
	['/video-editor', '/publications'],
	['/quick-cut', '/publications'],
	['/record', '/publications'],
	['/templates', '/publications'],
	['/prompts', '/publications'],
	['/voice-profiles', '/publications'],
	['/workflows', '/publications'],
	['/automations', '/publications'],
	['/grow', '/publications'],
	['/themes', '/settings?tab=preferences']
]);
export function removedRoutePath(pathname: string, search = ''): string | null {
	for (const [route, target] of removedRoutes) {
		if (pathname !== route && !pathname.startsWith(`${route}/`)) continue;
		// A sign-in at a network that returns to the old address brings its result along.
		return target === channelsPath && search ? `${target}&${search.slice(1)}` : target;
	}
	return null;
}
// A channel's own pages in the sidebar tree: Publish, Community and Insights
// filtered to it, as Buffer's channel menu.
export type ChannelArea = 'publish' | 'community' | 'insights';
export function channelAreaOf(pathname: string): ChannelArea | null {
	if (pathname === '/publications' || pathname === '/calendar') return 'publish';
	if (pathname === communityPath) return 'community';
	if (pathname === insightsPath) return 'insights';
	return null;
}
export function channelAreaPath(
	area: ChannelArea,
	channelId: string,
	publicationsHref: string
): string {
	const base =
		area === 'publish' ? publicationsHref : area === 'community' ? communityPath : insightsPath;
	const [path, query = ''] = base.split('?');
	const params = new URLSearchParams(query);
	params.set('channel', channelId);
	return `${path}?${params.toString()}`;
}
