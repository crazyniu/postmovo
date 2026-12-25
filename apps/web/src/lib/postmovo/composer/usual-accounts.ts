// The accounts a new post starts with, where the workspace has no group for it:
// the only account there is, or those of the last post sent from this device.
// Otherwise the author picks, so nothing goes to an account by mistake.
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

const storageKey = (workspaceId: string) => `postmovo.composer.accounts.${workspaceId}`;

export function usualAccounts(workspaceId: string, available: readonly string[]): string[] {
	if (available.length === 1) return [...available];
	const last = new Set(readLocalStorage(storageKey(workspaceId))?.split(','));
	return available.filter((id) => last.has(id));
}

export function rememberAccounts(workspaceId: string, accountIds: readonly string[]): void {
	writeLocalStorage(storageKey(workspaceId), accountIds.join(','));
}
