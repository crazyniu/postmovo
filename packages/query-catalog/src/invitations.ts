import { authQueryKeys } from "./auth";
import { openPostBootstrapQueryKeys } from "./bootstrap";
import type { QueryCachePlan } from "./cache-plan";
import { developerQueryKeys } from "./developer";
import { workspaceSettingsQueryKeys } from "./workspace-settings";

/** What joining a workspace changes, besides the bootstrap the invite page reloads itself. */
export function workspaceInvitationRefreshCachePlan(workspaceId: string): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: developerQueryKeys.mcpActivityRoot() },
      { queryKey: authQueryKeys.linkableOIDCProviders(), exact: true },
      { queryKey: authQueryKeys.security(), exact: true },
      { queryKey: workspaceSettingsQueryKeys.team(workspaceId), exact: true },
      { queryKey: workspaceSettingsQueryKeys.setup(workspaceId), exact: true },
    ],
  };
}

export function workspaceInvitationAcceptanceCachePlan(workspaceId: string): QueryCachePlan {
  return {
    invalidate: [
      { queryKey: openPostBootstrapQueryKeys.appRoot() },
      { queryKey: openPostBootstrapQueryKeys.workspaces(), exact: true },
      ...workspaceInvitationRefreshCachePlan(workspaceId).invalidate,
    ],
  };
}
