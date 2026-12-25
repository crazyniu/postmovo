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
import type {
	CommandPaletteGroup,
	CommandPaletteItem,
	CommandProvider
} from './palette-store.svelte';

import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
import { postmovoCommands } from '#lib/postmovo/commands.ts';

export interface AppCommandContext {
	unsavedChanges: UnsavedChangesContext | null;
}

function open(href: string) {
	return () => goto(resolveAppPath(href));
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
			{
				id: 'nav:inbox',
				label: m.common_inbox(),
				icon: 'communications',
				run: open('/community')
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
			{ id: 'create', heading: m.common_actions(), items: create },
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
