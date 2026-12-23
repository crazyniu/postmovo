import { accountCatalogQueryKeys } from "./accounts";
import type { QueryCachePlan } from "./cache-plan";
import { featureQueryKeys } from "./features";
import { openPostQueryKeys } from "./keys";
import { workspaceSettingsQueryKeys } from "./workspace-settings";

export function accountMutationCachePlan(workspaceId: string): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: openPostQueryKeys.accounts(workspaceId), exact: true },
      { queryKey: accountCatalogQueryKeys.publishingReadiness(workspaceId), exact: true },
      { queryKey: openPostQueryKeys.socialSets(workspaceId), exact: true },
      { queryKey: featureQueryKeys.all(workspaceId) },
      { queryKey: workspaceSettingsQueryKeys.setup(workspaceId), exact: true },
    ],
  };
}
