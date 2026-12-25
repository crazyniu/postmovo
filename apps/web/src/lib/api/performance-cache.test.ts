import { QueryObserver } from '@tanstack/svelte-query';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { expect, it, vi } from 'vitest';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { loadWorkspaceAccounts } from './performance-cache.ts';

// The composer opened from a page that was still loading its accounts, and the
// page's closing took the read away from both.
it('answers although the page whose read it joined closes', async () => {
	const answers: (() => void)[] = [];
	const read = vi.spyOn(queryAPI, 'listAccounts').mockImplementation(
		(_workspace, signal) =>
			new Promise((resolve, reject) => {
				signal?.addEventListener('abort', () => reject(new DOMException('', 'AbortError')));
				answers.push(() => resolve([]));
			})
	);
	const page = new QueryObserver(queryClient, workspaceAccountsQueryOptions(queryAPI, 'ws-1'));
	const closePage = page.subscribe(() => undefined);
	const accounts = loadWorkspaceAccounts('ws-1');
	closePage();
	await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2));
	answers[1]();
	await expect(accounts).resolves.toEqual([]);
});
