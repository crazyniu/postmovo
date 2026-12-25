import { isCancelledError, type QueryClient } from '@tanstack/svelte-query';
import {
	capabilityCatalogQueryOptions,
	openPostQueryKeys,
	publicationDetailQueryOptions,
	workspaceAccountsQueryOptions,
	workspaceSocialSetsQueryOptions,
	type OpenPostQueryAPI
} from '@openpost/query-catalog';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';

function createPerformanceCache(client: QueryClient, api: OpenPostQueryAPI) {
	// A read joins the one a page has under way. When that page closes, its read
	// is cancelled for everyone; whoever still waits here asks once more.
	async function once<T>(read: () => Promise<T>): Promise<T> {
		try {
			return await read();
		} catch (cause) {
			if (!isCancelledError(cause)) throw cause;
			return read();
		}
	}

	async function loadPublicationDetail(publicationId: string, workspaceId: string, force = false) {
		const options = publicationDetailQueryOptions(api, workspaceId, publicationId);
		if (force) {
			await client.invalidateQueries({
				queryKey: options.queryKey,
				exact: true,
				refetchType: 'none'
			});
		}
		return once(() => client.query(options));
	}

	async function loadCapabilityCatalog(force = false) {
		const options = capabilityCatalogQueryOptions(api);
		if (force) {
			await client.invalidateQueries({
				queryKey: options.queryKey,
				exact: true,
				refetchType: 'none'
			});
		}
		return once(() => client.query(options));
	}

	async function loadWorkspaceAccounts(workspaceId: string, force = false) {
		const options = workspaceAccountsQueryOptions(api, workspaceId);
		if (force) {
			await client.invalidateQueries({
				queryKey: options.queryKey,
				exact: true,
				refetchType: 'none'
			});
		}
		return once(() => client.query(options));
	}

	async function loadWorkspaceSocialSets(workspaceId: string, force = false) {
		const options = workspaceSocialSetsQueryOptions(api, workspaceId);
		if (force) {
			await client.invalidateQueries({
				queryKey: options.queryKey,
				exact: true,
				refetchType: 'none'
			});
		}
		return once(() => client.query(options));
	}

	function invalidateWorkspaceSocialSets(workspaceId: string): void {
		void client.invalidateQueries({
			queryKey: openPostQueryKeys.socialSets(workspaceId),
			exact: true,
			refetchType: 'none'
		});
	}

	function prefetchDraftComposerData(publicationId: string, workspaceId: string): void {
		const requests: Promise<unknown>[] = [loadCapabilityCatalog()];
		if (workspaceId) {
			requests.push(
				loadPublicationDetail(publicationId, workspaceId),
				loadWorkspaceAccounts(workspaceId),
				loadWorkspaceSocialSets(workspaceId)
			);
		}
		void Promise.allSettled(requests);
	}

	return {
		invalidateWorkspaceSocialSets,
		loadCapabilityCatalog,
		loadPublicationDetail,
		loadWorkspaceAccounts,
		loadWorkspaceSocialSets,
		prefetchDraftComposerData
	};
}

const performanceCache = createPerformanceCache(queryClient, queryAPI);

export const {
	invalidateWorkspaceSocialSets,
	loadCapabilityCatalog,
	loadPublicationDetail,
	loadWorkspaceAccounts,
	loadWorkspaceSocialSets,
	prefetchDraftComposerData
} = performanceCache;
