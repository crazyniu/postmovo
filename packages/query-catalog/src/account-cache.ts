import { analyticsQueryKeys } from "./analytics";
import type { QueryCachePlan } from "./cache-plan";
import { openPostQueryKeys } from "./keys";

export function accountMutationCachePlan(workspaceId: string): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: openPostQueryKeys.accounts(workspaceId), exact: true },
      { queryKey: openPostQueryKeys.socialSets(workspaceId), exact: true },
      // The numbers name the channels they belong to.
      { queryKey: analyticsQueryKeys.all(workspaceId) },
    ],
  };
}
