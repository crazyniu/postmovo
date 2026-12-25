// PostMovo fork: says by name which channel was just connected.
import { goto } from '$app/navigation';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { resolveAppPath } from '#lib/app-path.ts';
import { ui } from '#lib/stores/ui.svelte.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { showToast } from '#lib/toast.ts';

/** The way on: a post for the new channels, unless one waits for them already. */
function writePost(accountIDs: readonly string[]) {
	if (!workspaceCtx.currentWorkspace?.can_edit) return undefined;
	const accounts = new URLSearchParams({ account_ids: accountIDs.join(',') });
	return {
		actionLabel: m.common_create_post(),
		onAction: () => {
			if (ui.startNewPost()) void goto(resolveAppPath(`/?${accounts}`));
		},
		duration: 10_000
	};
}

export async function announceConnected(
	accountIDs: readonly string[],
	workspaceId: string,
	{ postWaits = false }: { postWaits?: boolean } = {}
): Promise<void> {
	if (!accountIDs.length) return;
	const next = postWaits ? undefined : writePost(accountIDs);
	if (accountIDs.length > 1) {
		showToast(m.postmovo_channels_summary({ count: accountIDs.length }), 'success', next);
		return;
	}
	// Loads the list again when it dates from before the connection.
	const accounts = await queryClient
		.fetchQuery(workspaceAccountsQueryOptions(queryAPI, workspaceId))
		.catch(() => []);
	const account = accounts.find(({ id }) => id === accountIDs[0]);
	showToast(
		account
			? m.postmovo_connect_done_title({ name: destinationAccountLabel(account) })
			: m.postmovo_channels_summary_one({ count: 1 }),
		'success',
		next
	);
}
