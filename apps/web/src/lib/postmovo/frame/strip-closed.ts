// Which signed-out channels somebody no longer wants to hear about above the
// app. The answer holds a week, in this browser, for each workspace.
import { z } from 'zod';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

const week = 7 * 24 * 60 * 60_000;
const storageKey = (workspaceId: string) => `postmovo.reconnect-closed.${workspaceId}`;
/** Channel IDs with the time until which they stay closed. */
const stored = z.record(z.string(), z.number());

function read(workspaceId: string): Record<string, number> {
	try {
		const { data } = stored.safeParse(
			JSON.parse(readLocalStorage(storageKey(workspaceId)) ?? '{}')
		);
		return data ?? {};
	} catch {
		return {};
	}
}

/** Those of the signed-out channels that stay closed. A mended one is forgotten, so it is told again. */
export function closedChannels(
	workspaceId: string,
	signedOut: readonly string[],
	now = Date.now()
): string[] {
	const before = read(workspaceId);
	const kept = Object.entries(before).filter(
		([id, until]) => until > now && signedOut.includes(id)
	);
	if (kept.length < Object.keys(before).length)
		writeLocalStorage(storageKey(workspaceId), JSON.stringify(Object.fromEntries(kept)));
	return kept.map(([id]) => id);
}

export function closeChannels(workspaceId: string, ids: readonly string[], now = Date.now()) {
	const closed = { ...read(workspaceId), ...Object.fromEntries(ids.map((id) => [id, now + week])) };
	writeLocalStorage(storageKey(workspaceId), JSON.stringify(closed));
}
