// PostMovo fork: the entries of the app's sidebar, in their order: the main
// pages, the developer pages, and the two that stay at its bottom.
import type { Component } from 'svelte';
import {
	BadgeCheck,
	ChartColumn,
	House,
	Image,
	Inbox,
	Lightbulb,
	Link,
	LockKeyhole,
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
}

export const mainEntries: readonly FrameEntry[] = [
	{ id: 'home', href: '/home', icon: House, label: m.preview_home },
	{
		id: 'connections',
		href: '/connections',
		icon: Unplug,
		label: m.postmovo_nav_connections,
		routes: ['/channels']
	},
	{
		id: 'posts',
		href: '/publications',
		icon: SquarePen,
		label: m.common_posts,
		routes: ['/calendar', '/']
	},
	{ id: 'analytics', href: '/insights', icon: ChartColumn, label: m.common_analytics },
	{ id: 'inbox', href: '/community', icon: Inbox, label: m.common_inbox },
	{ id: 'create', href: '/create', icon: Lightbulb, label: m.common_create },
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
	options: { linksHidden: boolean }
): boolean {
	const itemID = navigationItem.get(id);
	if (itemID) {
		return isNavigationItemAvailable(
			primaryNavigation.find((item) => item.id === itemID)!,
			workspace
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

/** The entry a page belongs to, or null for a page of its own such as Notifications. */
export function frameEntryOf(pathname: string): FrameEntry | null {
	return (
		[...mainEntries, ...developerEntries, ...bottomEntries].find((entry) =>
			[entry.href, ...(entry.routes ?? [])].some((route) => covers(route, pathname))
		) ?? null
	);
}

/** Whether the sidebar shows the Settings menu instead of the main one. */
export function inSettingsMenu(pathname: string): boolean {
	return covers('/settings', pathname);
}

/** The top bar's trail: where the page belongs, then its own name when it has another. */
export function frameTrail(pathname: string, title: string): string[] {
	const section = frameEntryOf(pathname)?.label() ?? '';
	return [section, title === section ? '' : title].filter(Boolean);
}
