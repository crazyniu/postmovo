// PostMovo fork: a post that failed because its channel is signed out leads
// straight to the sign-in, and every list marks the channel.
import { openPostQueryKeys } from '@openpost/query-catalog';
import type { SocialAccount } from '#lib/api/client.ts';
import { channelNeedsReconnect } from '#lib/postmovo/shell.ts';
import { queryClient } from '#lib/query/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { connectDialog } from './connect-dialog.svelte.ts';

/** Opens the sign-in of a channel that needs it; undefined when it is fine or this person may not connect. */
export function reconnectAction(account: SocialAccount | undefined): (() => void) | undefined {
	if (!account || !workspaceCtx.currentWorkspace?.can_connect) return undefined;
	if (!channelNeedsReconnect(account)) return undefined;
	return () => connectDialog.show(account.platform);
}

/** Publishing found out that a channel is signed out: read the channels again. */
export function refreshSignedOut(
	workspaceId: string,
	renditions: readonly { status: string; error_action?: string }[]
): void {
	if (!renditions.some(({ error_action }) => error_action === 'reconnect')) return;
	void queryClient.invalidateQueries({ queryKey: openPostQueryKeys.accounts(workspaceId) });
}
