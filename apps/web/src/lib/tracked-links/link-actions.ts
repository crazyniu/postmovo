import type { ThemeIconRole } from '@openpost/ui/themes/index';
import type { MoreAction } from '#lib/postmovo/kit/actions.ts';
import { writeClipboardText } from '#lib/clipboard.ts';
import { get } from 'svelte/store';
import { auth } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { errorStatus, toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { shortLabel } from './format.ts';
import {
	linkUpdate,
	updateLink,
	type TrackedLink,
	type TrackedLinkStatus
} from '#lib/query/tracked-links.ts';

interface LinkActionOptions {
	canEdit: boolean;
	busy: boolean;
	onEdit: () => void;
	onQR: () => void;
	onStatus: (status: TrackedLinkStatus) => void;
}

export async function copyShortLink(link: TrackedLink): Promise<void> {
	try {
		await writeClipboardText(link.short_url);
		showToast(m.common_copied(), 'success', { description: shortLabel(link) });
	} catch {
		showToast(m.interaction_copy_failed(), 'error', { description: link.short_url });
	}
}

/** What can be done with one link, in its row's menu and at the head of its drawer. */
export function linkActions(link: TrackedLink, options: LinkActionOptions): MoreAction[] {
	const { canEdit, busy, onEdit, onQR, onStatus } = options;
	const actions: MoreAction[] = [
		{ id: 'copy', label: m.common_copy_link(), icon: 'copy', run: () => void copyShortLink(link) },
		{ id: 'qr', label: m.links_qr(), icon: 'image', run: onQR },
		{
			id: 'open',
			label: m.links_open_destination(),
			icon: 'external-link',
			run: () => void window.open(link.destination, '_blank', 'noopener,noreferrer')
		}
	];
	if (!canEdit) return actions;
	const change = (id: string, icon: ThemeIconRole, status: TrackedLinkStatus): MoreAction => ({
		id,
		label: statusActionLabel(link.status, status),
		icon,
		reason: busy ? m.common_saving() : undefined,
		run: () => onStatus(status)
	});
	actions.unshift({ id: 'edit', label: m.common_edit(), icon: 'edit', run: onEdit });
	if (link.status === 'active') actions.push(change('pause', 'time', 'paused'));
	if (link.status === 'paused') actions.push(change('resume', 'launch', 'active'));
	else if (link.status === 'archived') actions.push(change('restore', 'refresh', 'active'));
	if (link.status === 'active') actions.push(change('archive', 'archive', 'archived'));
	return actions;
}

function statusActionLabel(previous: TrackedLinkStatus, next: TrackedLinkStatus) {
	if (next === 'paused') return m.video_editor_pause();
	if (next === 'archived') return m.engagement_archive();
	return previous === 'archived' ? m.common_restore() : m.ideate_resume();
}

/** Changes a link's state and offers the way back, because visitors notice at once. */
export async function changeLinkStatus(
	workspaceId: string,
	link: TrackedLink,
	status: TrackedLinkStatus,
	undoable = true
): Promise<TrackedLink | undefined> {
	const identity = auth.captureIdentity();
	const inScope = () =>
		auth.isIdentityCurrent(identity) && workspaceCtx.currentWorkspace?.id === workspaceId;
	try {
		const saved = await updateLink(workspaceId, link.id, linkUpdate(link, { status }));
		if (!inScope()) return saved;
		const message =
			status === 'paused'
				? m.links_paused()
				: status === 'archived'
					? m.links_archived()
					: m.links_resumed();
		showToast(
			message,
			'success',
			undoable
				? {
						actionLabel: m.common_undo(),
						onAction: () => {
							if (inScope()) void changeLinkStatus(workspaceId, saved, link.status, false);
						}
					}
				: undefined
		);
		return saved;
	} catch (error) {
		if (!inScope()) return;
		if (errorStatus(error) === 401 && get(auth).sessionExpired) {
			// The sign-in dialog obscures transient feedback. Offer the rejected
			// action once the same user returns, keeping the original revision.
			const unsubscribe = auth.subscribe((state) => {
				if (state.sessionExpired) return;
				unsubscribe();
				if (!inScope()) return;
				showToast(m.links_unchanged(), 'error', {
					description: shortLabel(link),
					duration: 12000,
					actionLabel: statusActionLabel(link.status, status),
					onAction: () => {
						if (inScope()) void changeLinkStatus(workspaceId, link, status, undoable);
					}
				});
			});
		} else showToast(toUserMessage(error, m.common_save_failed()), 'error');
		return undefined;
	}
}
