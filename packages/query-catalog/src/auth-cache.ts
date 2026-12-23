import { authQueryKeys } from "./auth";
import type { QueryCachePlan } from "./cache-plan";
import { workspaceSettingsQueryKeys } from "./workspace-settings";

export function passwordChangeCachePlan(): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: authQueryKeys.security(), exact: true },
      { queryKey: authQueryKeys.sessions(), exact: true },
    ],
  };
}

export function emailChangeCachePlan(workspaceIds: readonly string[]): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: authQueryKeys.sessions(), exact: true },
      ...[...new Set(workspaceIds.filter(Boolean))].map((workspaceId) => ({
        queryKey: workspaceSettingsQueryKeys.team(workspaceId),
        exact: true as const,
      })),
    ],
  };
}
