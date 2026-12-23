import type { QueryClient } from '@tanstack/query-core';
import type { QueryCachePlan } from '@openpost/query-catalog';

type PlannedQueryCache = Pick<QueryClient, 'invalidateQueries'>;

export async function executeQueryCachePlan(cache: PlannedQueryCache, plan: QueryCachePlan) {
	await Promise.all(plan.invalidate.map((filters) => cache.invalidateQueries(filters)));
}
