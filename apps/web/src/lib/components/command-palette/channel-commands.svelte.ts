/**
 * Channels in the command palette: once the search names one, what can be done
 * with it. Call `registerChannelCommands()` from a component's initialisation.
 */
import { createQuery } from '@tanstack/svelte-query';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { goto } from '$app/navigation';
import type { SocialAccount, Workspace } from '#lib/api/client.ts';
import { resolveAppPath } from '#lib/app-path.ts';
import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
import { m } from '#lib/paraglide/messages.js';
import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
import { copyText } from '#lib/postmovo/kit/copy.ts';
import { queryAPI } from '#lib/query/api.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import {
	commandPalette,
	registerCommandProvider,
	type CommandPaletteItem
} from './palette-store.svelte.ts';

/** A network's name can fit every channel; the search goes on until few are left. */
const mostChannels = 6;

function channelItems(
	account: SocialAccount,
	{ can_edit: canEdit, can_connect: canConnect }: Pick<Workspace, 'can_edit' | 'can_connect'>
): CommandPaletteItem[] {
	const channel = destinationAccountLabel(account);
	const id = encodeURIComponent(account.id);
	const open = (href: string) => () => goto(resolveAppPath(href));
	const items: (CommandPaletteItem | false)[] = [
		canEdit && {
			id: `channel:post:${account.id}`,
			label: m.common_new_post(),
			icon: 'compose',
			run: () => openComposerDialog(resolveAppPath(`/?account_ids=${id}`))
		},
		{
			id: `channel:comments:${account.id}`,
			label: m.common_comments(),
			icon: 'communications',
			run: open(`/community?channel=${id}`)
		},
		{
			id: `channel:posts:${account.id}`,
			label: m.common_posts(),
			icon: 'publications',
			run: open(`/publications?channel=${id}`)
		},
		canConnect && {
			id: `channel:reconnect:${account.id}`,
			label: m.video_editor_gate_reconnect_cta(),
			icon: 'refresh',
			run: () => connectDialog.reconnect(account)
		},
		{
			id: `channel:copy:${account.id}`,
			label: m.postmovo_palette_copy_channel_id(),
			icon: 'copy',
			run: () => copyText(account.id)
		}
	];
	return items.filter((item) => item !== false).map((item) => ({ ...item, context: channel }));
}

export function registerChannelCommands(): void {
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId) && commandPalette.isOpen
	}));
	$effect(() =>
		registerCommandProvider(
			'channels',
			() => {
				const workspace = workspaceCtx.currentWorkspace;
				const search = commandPalette.query.trim().toLocaleLowerCase();
				if (!workspace || !search) return [];
				const items = (accounts.data ?? [])
					.filter((account) =>
						destinationAccountLabel(account).toLocaleLowerCase().includes(search)
					)
					.slice(0, mostChannels)
					.flatMap((account) => channelItems(account, workspace));
				if (!items.length) return [];
				return [{ id: 'channels', heading: m.postmovo_sidebar_channels(), items }];
			},
			{ order: 5 }
		)
	);
}
