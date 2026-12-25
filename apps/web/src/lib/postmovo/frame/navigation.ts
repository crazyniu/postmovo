// PostMovo fork: the entries of the app's sidebar, in their order: the main
// pages, the developer pages, and the two that stay at its bottom.
import type { Component } from 'svelte';
import {
	AtSign,
	BadgeCheck,
	ChartColumn,
	ChartLine,
	Files,
	House,
	Image,
	Inbox,
	LayoutTemplate,
	Lightbulb,
	Link,
	List,
	LockKeyhole,
	MessageCircle,
	Rss,
	ScrollText,
	SlidersHorizontal,
	SquarePen,
	Unplug,
	UserRound,
	Webhook
} from '@lucide/svelte';
import {
	isConfinedApprover,
	isNavigationItemAvailable,
	primaryNavigation,
	type PrimaryNavigationItem
} from '#lib/app-navigation.ts';
import { m } from '#lib/paraglide/messages.js';

export type FrameEntryID =
	| 'home'
	| 'connections'
	| 'posts'
	| 'analytics'
	| 'inbox'
	| 'create'
	| 'approvals'
	| 'links'
	| 'media'
	| 'api-keys'
	| 'webhooks'
	| 'logs'
	| 'members'
	| 'settings';

export interface FrameEntry {
	id: FrameEntryID;
	href: string;
	icon: Component;
	label: () => string;
	/** The other addresses that belong to it; its own is always one. */
	routes?: readonly string[];
	/** The pages of a section with several: they take the sidebar while one is open. */
	pages?: readonly FramePage[];
}

export interface FramePage {
	id: string;
	href: string;
	icon: Component;
	label: () => string;
	routes?: readonly string[];
	/** Left out for a client who only approves. */
	members?: boolean;
}

export const mainEntries: readonly FrameEntry[] = [
	{ id: 'home', href: '/home', icon: House, label: m.preview_home },
	{
		id: 'connections',
		href: '/connections',
		icon: Unplug,
		label: m.postmovo_nav_connections
	},
	{
		id: 'posts',
		href: '/publications',
		icon: SquarePen,
		label: m.common_posts,
		pages: [
			{
				id: 'all',
				href: '/publications',
				icon: Files,
				label: m.common_all_posts,
				routes: ['/calendar', '/']
			},
			{
				id: 'queues',
				href: '/queues',
				icon: List,
				label: m.postmovo_queues,
				routes: ['/channels'],
				members: true
			}
		]
	},
	{
		id: 'analytics',
		href: '/insights',
		icon: ChartColumn,
		label: m.common_analytics,
		pages: [
			{ id: 'posting', href: '/insights', icon: ChartLine, label: m.postmovo_analytics_posting },
			{ id: 'inbox', href: '/insights/inbox', icon: MessageCircle, label: m.common_inbox }
		]
	},
	{
		id: 'inbox',
		href: '/community',
		icon: Inbox,
		label: m.common_inbox,
		pages: [
			{ id: 'comments', href: '/community', icon: MessageCircle, label: m.common_comments },
			{ id: 'mentions', href: '/community/mentions', icon: AtSign, label: m.common_mentions }
		]
	},
	{
		id: 'create',
		href: '/create',
		icon: Lightbulb,
		label: m.common_create,
		pages: [
			{ id: 'ideas', href: '/create', icon: Lightbulb, label: m.common_ideas },
			{
				id: 'templates',
				href: '/create/templates',
				icon: LayoutTemplate,
				label: m.common_templates
			},
			{ id: 'feeds', href: '/create/feeds', icon: Rss, label: m.postmovo_nav_feeds }
		]
	},
	{ id: 'approvals', href: '/review', icon: BadgeCheck, label: m.postmovo_publish_approvals },
	{ id: 'links', href: '/analytics/links', icon: Link, label: m.compose_ai_context_links },
	{ id: 'media', href: '/media', icon: Image, label: m.postmovo_admin_media_library }
];

export const developerEntries: readonly FrameEntry[] = [
	{ id: 'api-keys', href: '/api-keys', icon: LockKeyhole, label: m.postmovo_apps_api },
	{ id: 'webhooks', href: '/webhooks', icon: Webhook, label: m.postmovo_settings_webhooks },
	{ id: 'logs', href: '/logs', icon: ScrollText, label: m.postmovo_nav_logs }
];

export const bottomEntries: readonly FrameEntry[] = [
	{ id: 'members', href: '/members', icon: UserRound, label: m.settings_members },
	{ id: 'settings', href: '/settings', icon: SlidersHorizontal, label: m.common_settings }
];

type FrameWorkspace =
	| { role: string; can_approve: boolean; can_edit: boolean; review_only_access?: boolean }
	| null
	| undefined;

const navigationItem = new Map<FrameEntryID, PrimaryNavigationItem['id']>([
	['posts', 'publications'],
	['analytics', 'analytics'],
	['inbox', 'communications'],
	['approvals', 'review']
]);

/** Whether this person's sidebar has an entry. A client who only approves sees posts, approvals and settings. */
export function frameEntryShown(
	id: FrameEntryID,
	workspace: FrameWorkspace,
	options: { linksHidden: boolean; hasTeam: boolean }
): boolean {
	const itemID = navigationItem.get(id);
	if (itemID) {
		return isNavigationItemAvailable(
			primaryNavigation.find((item) => item.id === itemID)!,
			workspace,
			options.hasTeam
		);
	}
	if (id === 'settings') return true;
	if (isConfinedApprover(workspace)) return false;
	if (id === 'links') return !options.linksHidden;
	if (id === 'create' || id === 'webhooks') return Boolean(workspace?.can_edit);
	return true;
}

function covers(route: string, pathname: string): boolean {
	return pathname === route || (route !== '/' && pathname.startsWith(`${route}/`));
}

type Place = { href: string; routes?: readonly string[] };
/** How much of an address a place accounts for; none when it is elsewhere. */
const reach = (place: Place, pathname: string) =>
	Math.max(
		0,
		...[place.href, ...(place.routes ?? [])]
			.filter((route) => covers(route, pathname))
			.map((route) => route.length)
	);
const holds = (place: Place, pathname: string) => reach(place, pathname) > 0;

/** The entry a page belongs to, or null for a page of its own such as Notifications. */
export function frameEntryOf(pathname: string): FrameEntry | null {
	return (
		[...mainEntries, ...developerEntries, ...bottomEntries].find(
			(entry) => holds(entry, pathname) || entry.pages?.some((page) => holds(page, pathname))
		) ?? null
	);
}

/** The pages of a section this person can open; none when there is only one. */
export function framePages(entry: FrameEntry | null, workspace: FrameWorkspace): FramePage[] {
	const pages = (entry?.pages ?? []).filter(
		(page) => !page.members || !isConfinedApprover(workspace)
	);
	return pages.length > 1 ? pages : [];
}
export function framePageOf(entry: FrameEntry | null, pathname: string): FramePage | null {
	// One page's address can start with another's: the closest one counts.
	const [closest] = (entry?.pages ?? [])
		.filter((page) => holds(page, pathname))
		.toSorted((a, b) => reach(b, pathname) - reach(a, pathname));
	return closest ?? null;
}

/** Whether the sidebar shows the Settings menu instead of the main one. */
export function inSettingsMenu(pathname: string): boolean {
	return covers('/settings', pathname);
}

/** The name in the top bar: the page's own, or its section's until the page has said it. */
export function frameTitle(pathname: string, title: string): string {
	return title || (frameEntryOf(pathname)?.label() ?? '');
}

/** The section written before that name, on every page of it but the first. */
export function frameSection(pathname: string): FrameEntry | null {
	const entry = frameEntryOf(pathname);
	const page = framePageOf(entry, pathname);
	return page && page !== entry?.pages?.[0] ? entry : null;
}
