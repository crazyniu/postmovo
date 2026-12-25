// PostMovo fork: the requests behind Settings › API that the shared query
// catalogue does not own — request usage and app clients — plus the key and
// client changes, each refreshing what it affects.
import { developerQueryKeys } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type AppClient = components['schemas']['AppClientResponse'];
export type APIKeyScope = 'api:read' | 'api:write' | 'cli:full';

const usageKey = ['postmovo', 'api-usage'] as const;
const memberKeysKey = (workspaceId: string) =>
	['postmovo', 'member-api-keys', workspaceId] as const;
const clientsKey = ['postmovo', 'app-clients'] as const;

export function apiUsageQueryOptions() {
	return {
		queryKey: usageKey,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_api_usage_failed(),
				request: (requestSignal) => client.GET('/api-usage', { signal: requestSignal })
			});
			return data;
		}
	};
}

export function appClientsQueryOptions() {
	return {
		queryKey: clientsKey,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_api_clients_failed(),
				request: (requestSignal) => client.GET('/app-clients', { signal: requestSignal })
			});
			return data;
		}
	};
}

/** The keys the workspace's members made that work in it; admins only. */
export function memberKeysQueryOptions(workspaceId: string, enabled: boolean) {
	return {
		enabled: enabled && Boolean(workspaceId),
		queryKey: memberKeysKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.settings_tokens_load_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/api-keys', {
						params: { path: { id: workspaceId } },
						signal: requestSignal
					})
			});
			return data ?? [];
		}
	};
}

type KeyExpiry = { never_expires: true } | { expires_at: string };

/** Creates a key and returns it; this is the only time the server gives it out. */
export async function createAPIKey(input: {
	name: string;
	scope: APIKeyScope;
	workspaceId: string;
	expiry: KeyExpiry;
}): Promise<string> {
	const result = await client.POST('/api-tokens', {
		body: {
			name: input.name,
			scope: input.scope,
			workspace_id: input.workspaceId,
			...input.expiry
		}
	});
	if (result.error !== undefined) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: developerQueryKeys.apiTokens() });
	return result.data.token;
}

export async function revokeAPIToken(id: string): Promise<void> {
	const result = await client.DELETE('/api-tokens/{id}', { params: { path: { id } } });
	if (result.error !== undefined) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: developerQueryKeys.apiTokens() });
}

/** Ends a key another member made for this workspace. */
export async function revokeMemberKey(workspaceId: string, id: string): Promise<void> {
	const result = await client.DELETE('/workspaces/{id}/api-keys/{key_id}', {
		params: { path: { id: workspaceId, key_id: id } }
	});
	if (result.error !== undefined) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: memberKeysKey(workspaceId) });
}

/** Creates an app client; a confidential one comes back with its secret, once. */
export async function createAppClient(input: {
	name: string;
	clientType: AppClient['client_type'];
	redirectUris: string[];
	scopes: string[];
}): Promise<{ client: AppClient; secret: string }> {
	const result = await client.POST('/app-clients', {
		body: {
			name: input.name,
			client_type: input.clientType,
			redirect_uris: input.redirectUris,
			allowed_scopes: input.scopes
		}
	});
	if (result.error !== undefined) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: clientsKey });
	return { client: result.data.client, secret: result.data.client_secret ?? '' };
}

export async function deleteAppClient(id: string): Promise<void> {
	const result = await client.DELETE('/app-clients/{id}', { params: { path: { id } } });
	if (result.error !== undefined) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: clientsKey });
}

/** Replaces a confidential client's secret; the old one stops working. */
export async function rotateAppClientSecret(id: string): Promise<string> {
	const result = await client.POST('/app-clients/{id}/secret', { params: { path: { id } } });
	if (result.error !== undefined) throw apiProblem(result);
	return result.data.client_secret;
}

export type APIUsage = Awaited<ReturnType<ReturnType<typeof apiUsageQueryOptions>['queryFn']>>;
