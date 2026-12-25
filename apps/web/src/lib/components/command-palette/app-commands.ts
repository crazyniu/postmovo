import { goto } from '$app/navigation';
import { setMode } from 'mode-watcher';
import { resolveAppPath } from '#lib/app-path.ts';
import { m } from '#lib/paraglide/messages.js';
import { ui } from '#lib/stores/ui.svelte.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { publicationView } from '#lib/stores/publication-view.svelte.ts';
import { getSettingsDestinations, settingsDestinationIcons } from '#lib/settings-navigation.ts';
import type { Workspace } from '#lib/api/client.ts';
import type { UnsavedChangesContext } from '#lib/unsaved-changes.svelte.ts';
import {
	commandPalette,
	type CommandPaletteGroup,
	type CommandPaletteItem,
	type CommandProvider
} from './palette-store.svelte';

import { copyText } from '#lib/postmovo/kit/copy.ts';
import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
import type { PostStatus } from '#lib/postmovo/publish/post-status.ts';
import { postmovoCommands } from '#lib/postmovo/commands.ts';

const postsByStatus = [
	{ status: 'draft', label: m.command_palette_posts_drafts },
	{ status: 'scheduled', label: m.command_palette_posts_scheduled },
	{ status: 'approval', label: m.command_palette_posts_approval },
	{ status: 'published', label: m.command_palette_posts_published },
	{ status: 'failed', label: m.command_palette_posts_failed }
] satisfies { status: PostStatus; label: () => string }[];

export interface AppCommandContext {
	unsavedChanges: UnsavedChangesContext | null;
}

function open(href: string) {
	return () => goto(resolveAppPath(href));
}

/** The address of what is on screen, for somebody who may be in another workspace. */
function pageLink(workspaceID: string | undefined): string {
	const url = new URL(window.location.href);
	if (workspaceID) url.searchParams.set('workspace_id', workspaceID);
	return url.href;
}

export function createAppCommandProvider(context: AppCommandContext): CommandProvider {
	async function switchWorkspace(workspace: Workspace) {
		if (workspace.id === workspaceCtx.currentWorkspace?.id) return;
		const { unsavedChanges } = context;
		if (unsavedChanges && !(await unsavedChanges.confirmDiscard('workspace-switch'))) return;
		await workspaceCtx.setWorkspace(workspace);
	}

	function newPost() {
		if (!ui.startNewPost()) return;
		return goto(resolveAppPath('/'));
	}

	return () => {
		const workspace = workspaceCtx.currentWorkspace;
		const canEdit = Boolean(workspace?.can_edit);
		const settingsLabel = m.common_settings();
		const linksLabel = m.compose_ai_context_links();

		const navigation: CommandPaletteItem[] = [
			{ id: 'nav:home', label: m.preview_home(), icon: 'home', run: open('/home') },
			{
				id: 'nav:posts',
				label: m.common_posts(),
				icon: 'publications',
				run: open(publicationView.href)
			},
			{
				id: 'nav:posts-calendar',
				label: m.command_palette_posts_calendar(),
				icon: 'calendar',
				context: m.common_posts(),
				run: () => {
					publicationView.remember('calendar');
					return goto(resolveAppPath('/calendar'));
				}
			},
			{
				id: 'nav:posts-list',
				label: m.command_palette_posts_list(),
				icon: 'publications',
				context: m.common_posts(),
				run: () => {
					publicationView.remember('list');
					return goto(resolveAppPath('/publications'));
				}
			},
			...postsByStatus.map(
				({ status, label }): CommandPaletteItem => ({
					id: `nav:posts:${status}`,
					label: label(),
					icon: 'publications',
					context: m.common_posts(),
					run: open(`/publications?status=${status}`)
				})
			),
			{
				id: 'nav:queues',
				label: m.postmovo_queues(),
				icon: 'time',
				context: m.common_posts(),
				run: open('/queues')
			},
			{
				id: 'nav:inbox',
				label: m.common_inbox(),
				icon: 'communications',
				run: open('/community')
			},
			{
				id: 'nav:mentions',
				label: m.common_mentions(),
				icon: 'communications',
				context: m.common_inbox(),
				run: open('/community/mentions')
			},
			{
				id: 'nav:notifications',
				label: m.common_notifications(),
				icon: 'notification',
				run: open('/inbox/notifications')
			},
			{
				id: 'nav:analytics',
				label: m.common_analytics(),
				icon: 'analytics',
				run: open('/insights')
			},
			{
				id: 'nav:links',
				label: linksLabel,
				icon: 'link',
				run: open('/analytics/links')
			},
			{
				id: 'nav:link-clicks',
				label: m.common_clicks(),
				icon: 'analytics',
				context: linksLabel,
				run: open('/analytics/links/clicks')
			},
			...(canEdit
				? [
						{
							id: 'nav:ideas',
							label: m.common_create(),
							keywords: [m.common_ideas(), m.common_drafts()],
							icon: 'sparkles',
							run: open('/create')
						} satisfies CommandPaletteItem,
						{
							id: 'nav:templates',
							label: m.common_templates(),
							icon: 'publications',
							context: m.common_create(),
							run: open('/create/templates')
						} satisfies CommandPaletteItem,
						{
							id: 'nav:feeds',
							label: m.preview_feeds(),
							icon: 'link',
							context: m.common_create(),
							run: open('/create/feeds')
						} satisfies CommandPaletteItem
					]
				: []),
			{
				id: 'nav:media',
				label: m.common_media(),
				icon: 'media',
				run: open('/media')
			},
			{ id: 'nav:logs', label: m.postmovo_nav_logs(), icon: 'code', run: open('/logs') },
			{
				id: 'nav:settings',
				label: settingsLabel,
				icon: 'settings',
				run: open('/settings')
			},
			...getSettingsDestinations({
				workspace,
				workspaceLoading: workspaceCtx.loading
			}).map(
				(destination): CommandPaletteItem => ({
					id: `nav:settings:${destination.id}`,
					label: destination.label,
					icon: settingsDestinationIcons[destination.id],
					context: destination.ownPage ? undefined : settingsLabel,
					keywords: [settingsLabel],
					run: open(destination.href)
				})
			)
		];

		const others: CommandPaletteItem[] = [
			{
				id: 'create:api-key',
				label: m.postmovo_home_create_key(),
				icon: 'code',
				context: m.postmovo_apps_api(),
				run: open('/api-keys?new=1')
			},
			...(canEdit
				? [
						{
							id: 'create:webhook',
							label: m.postmovo_webhooks_add(),
							icon: 'swap',
							context: m.postmovo_settings_webhooks(),
							run: open('/webhooks?new=1')
						} satisfies CommandPaletteItem
					]
				: []),
			...(workspace?.role === 'admin'
				? [
						{
							id: 'create:member',
							label: m.postmovo_team_invite(),
							icon: 'users',
							context: m.settings_members(),
							run: open('/members?new=1')
						} satisfies CommandPaletteItem
					]
				: []),
			{
				id: 'page:copy-link',
				label: m.command_palette_copy_page(),
				icon: 'copy',
				run: () => copyText(pageLink(workspace?.id))
			},
			{
				id: 'help:shortcuts',
				label: m.command_palette_shortcuts(),
				icon: 'help',
				run: () => {
					commandPalette.shortcutsOpen = true;
				}
			}
		];

		const create: CommandPaletteItem[] = canEdit
			? [
					{
						id: 'create:post',
						label: m.common_new_post(),
						icon: 'compose',
						run: newPost
					},
					...(workspace?.can_connect
						? [
								{
									id: 'create:channel',
									label: m.postmovo_sidebar_connect_channel(),
									icon: 'link',
									run: () => connectDialog.show()
								} satisfies CommandPaletteItem
							]
						: [])
				]
			: [];

		const workspaces: CommandPaletteItem[] = [
			...workspaceCtx.workspaces
				.filter((candidate) => candidate.id !== workspace?.id)
				.map(
					(candidate): CommandPaletteItem => ({
						id: `workspace:switch:${candidate.id}`,
						label: m.command_palette_switch_workspace({ name: candidate.name }),
						icon: 'swap',
						keywords: [candidate.name, m.sidebar_switch_workspace()],
						run: () => switchWorkspace(candidate)
					})
				),
			{
				id: 'workspace:settings',
				label: m.common_workspace_settings(),
				icon: 'settings',
				run: open('/settings?tab=general')
			}
		];

		const preferences: CommandPaletteItem[] = [
			{
				id: 'preferences:light',
				label: m.command_palette_theme_light(),
				icon: 'appearance',
				run: () => setMode('light')
			},
			{
				id: 'preferences:dark',
				label: m.command_palette_theme_dark(),
				icon: 'appearance',
				run: () => setMode('dark')
			},
			{
				id: 'preferences:system',
				label: m.command_palette_theme_system(),
				icon: 'appearance',
				run: () => setMode('system')
			}
		];

		const groups: CommandPaletteGroup[] = [
			{ id: 'create', heading: m.common_actions(), items: [...create, ...others] },
			{
				id: 'navigation',
				heading: m.command_palette_group_navigation(),
				items: navigation
			},
			{ id: 'workspace', heading: m.settings_workspace(), items: workspaces },
			{
				id: 'preferences',
				heading: m.common_preferences(),
				items: preferences
			}
		];
		// PostMovo fork: hidden areas' commands leave the palette.
		return postmovoCommands(groups);
	};
}
