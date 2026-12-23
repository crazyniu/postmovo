import type { QueryCachePlan } from "./cache-plan";
import { openPostQueryKeys } from "./keys";
import { workspaceSettingsQueryKeys } from "./workspace-settings";

export function accountMutationCachePlan(workspaceId: string): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: openPostQueryKeys.accounts(workspaceId), exact: true },
      { queryKey: openPostQueryKeys.socialSets(workspaceId), exact: true },
      { queryKey: workspaceSettingsQueryKeys.setup(workspaceId), exact: true },
    ],
  };
}
