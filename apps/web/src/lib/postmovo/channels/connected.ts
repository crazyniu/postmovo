// PostMovo fork: says by name which channel was just connected.
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { showToast } from '#lib/toast.ts';

export async function announceConnected(
	accountIDs: readonly string[],
	workspaceId: string
): Promise<void> {
	if (!accountIDs.length) return;
	if (accountIDs.length > 1) {
		showToast(m.postmovo_channels_summary({ count: accountIDs.length }), 'success');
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
		'success'
	);
}
