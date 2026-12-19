// PostMovo fork: the hosted connect page's public endpoints. They are left out
// of the published API contract, so they are called directly.
export interface ConnectOption {
	id: string;
	username?: string;
	display_name?: string;
	avatar_url?: string;
	description?: string;
}

export interface ConnectPage {
	workspace_name: string;
	status: 'open' | 'selecting' | 'connected' | 'failed' | 'expired';
	platforms: string[] | null;
	platform?: string;
	options?: ConnectOption[] | null;
	accounts?: { id: string; platform: string; username: string; avatar_url?: string }[] | null;
	error?: string;
	return_url: string;
	return_host: string;
	expires_at: string;
}

/** The page shows its own copy for each status, so only the status is kept. */
export class ConnectPageError extends Error {
	constructor(readonly status: number) {
		super(`connect page request failed with ${status}`);
	}
}

async function call<T>(path: string, init?: RequestInit): Promise<T> {
	const response = await fetch(`/api/v1/connect/${path}`, {
		credentials: 'same-origin',
		...init,
		headers: { accept: 'application/json', 'content-type': 'application/json' }
	});
	if (!response.ok) throw new ConnectPageError(response.status);
	// SAFETY: the server's ConnectPage and StartConnect bodies have these shapes.
	return (await response.json()) as T;
}

export function loadConnectPage(token: string) {
	return call<ConnectPage>(encodeURIComponent(token));
}

export async function startConnecting(token: string, platform: string) {
	const { url } = await call<{ url: string }>(`${encodeURIComponent(token)}/start`, {
		method: 'POST',
		body: JSON.stringify({ platform })
	});
	return url;
}

export function chooseAccounts(token: string, selectionIDs: string[]) {
	return call<ConnectPage>(`${encodeURIComponent(token)}/selection`, {
		method: 'POST',
		body: JSON.stringify({ selection_ids: selectionIDs })
	});
}
