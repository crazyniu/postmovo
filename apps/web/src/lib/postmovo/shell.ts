// PostMovo fork: reads and lists for the Buffer-style sidebar.
import type { ThemeIconRole } from '@openpost/ui/themes/index';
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

export type OptionalArea = {
	id: string;
	href: string;
	icon: ThemeIconRole;
	label: () => string;
};

// Areas with a page of their own, in sidebar order. The other admin-only
// features live inside settings or the composer.
const optionalAreaPages: OptionalArea[] = [
	{ id: 'studio', href: '/prompts', icon: 'editors', label: () => m.nav_studio() },
	{ id: 'automations', href: '/workflows', icon: 'repeat', label: () => m.nav_automations() },
	{ id: 'messages', href: '/inbox/messages', icon: 'mail', label: () => m.common_messages() },
	{
		id: 'links',
		href: '/analytics/links',
		icon: 'link',
		label: () => m.compose_ai_context_links()
	},
	{ id: 'grow', href: '/grow', icon: 'growth', label: () => m.account_setup_feature_grow_label() },
	{
		id: 'media_library',
		href: '/media',
		icon: 'media',
		label: () => m.postmovo_admin_media_library()
	}
];

// The optional areas this instance offers join the main navigation. The rest
// appear for nobody in the app: operators work in the separate admin console.
export function releasedAreas(adminOnly: readonly string[]): OptionalArea[] {
	const limited = new Set(adminOnly);
	return optionalAreaPages.filter((area) => !limited.has(area.id));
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

// Routes of each area OPENPOST_ADMIN_ONLY_FEATURES can hide, matched by prefix.
const hiddenAreaRoutes = new Map<string, readonly string[]>([
	['studio', ['/prompts', '/voice-profiles']],
	['automations', ['/workflows', '/automations']],
	['messages', ['/inbox/messages']],
	['grow', ['/grow']],
	['links', ['/analytics/links']],
	['media_library', ['/media']],
	['public_profiles', ['/u']]
]);

// Whether a page belongs to an area hidden from the current user.
export function isHiddenAreaRoute(pathname: string, hidden: readonly string[]): boolean {
	return hidden.some((area) =>
		(hiddenAreaRoutes.get(area) ?? []).some(
			(route) => pathname === route || pathname.startsWith(`${route}/`)
		)
	);
}

// PostMovo fork: Buffer's Create, Community and Insights replace Scratchpad,
// the Inbox and Analytics in the customer's navigation; upstream's pages stay
// for admins.
export const createPath = '/create';
export const communityPath = '/community';
export const insightsPath = '/insights';
// Upstream's own pages for the same work send a customer to Buffer's page;
// an admin, who has no hidden area, keeps them.
const replacedRoutes = new Map<string, string>([
	['/ideate', createPath],
	['/inbox', communityPath],
	['/inbox/engagement', communityPath],
	['/analytics', insightsPath],
	['/accounts', '/settings?tab=channels']
]);
// Addresses of upstream pages that PostMovo removed, and where an old bookmark
// lands instead of a missing page: Studio's editors on Publish, themes on the
// light and dark switch.
const removedRoutes = new Map<string, string>([
	['/studio', '/publications'],
	['/image-editor', '/publications'],
	['/video-editor', '/publications'],
	['/quick-cut', '/publications'],
	['/record', '/publications'],
	['/templates', '/publications'],
	['/themes', '/settings?tab=preferences']
]);
export function removedRoutePath(pathname: string): string | null {
	for (const [route, target] of removedRoutes) {
		if (pathname === route || pathname.startsWith(`${route}/`)) return target;
	}
	return null;
}
export function replacedRoutePath(pathname: string, hidden: readonly string[]): string | null {
	if (!hidden.length) return null;
	return replacedRoutes.get(pathname.replace(/\/$/, '') || '/') ?? null;
}
// The phone's More menu, as the sidebar: no entry of a hidden area, and for a
// customer Buffer's pages in place of upstream's.
const moreMenuAreas = new Map<string, string>([
	['studio', 'studio'],
	['workflows', 'automations'],
	['links', 'links'],
	['media', 'media_library']
]);
const moreMenuReplaced = new Map<string, { href: string; label: () => string }>([
	['ideate', { href: createPath, label: m.common_create }],
	['media', { href: '/media', label: m.postmovo_admin_media_library }],
	['accounts', { href: '/settings?tab=channels', label: m.postmovo_sidebar_channels }]
]);
export function moreMenuEntry(
	id: string,
	href: string,
	hidden: readonly string[]
): { href: string; label?: () => string } | null {
	if (hidden.includes(moreMenuAreas.get(id) ?? '')) return null;
	if (!hidden.length) return { href };
	return moreMenuReplaced.get(id) ?? { href };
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
export function postmovoNavigationPath(id: string, href: string, publicationsHref: string): string {
	if (id === 'publications') return publicationsHref;
	if (id === 'ideate') return createPath;
	if (id === 'communications') return communityPath;
	if (id === 'analytics') return insightsPath;
	return href;
}
