import type { components } from "@openpost/api-contract";
import type { QueryFunctionContext } from "@tanstack/query-core";
import { openPostBootstrapQueryKeys } from "./bootstrap";
import { openPostWorkspaceKey } from "./keys";
import { openPostQueryPolicy, queryStaleTime } from "./policies";

export type WorkspaceTeam = components["schemas"]["WorkspaceTeamOutputBody"];
export type WorkspaceSettings = components["schemas"]["GetWorkspaceSettingsOutputBody"];
export type WorkspaceDeletionPreview = components["schemas"]["WorkspaceDeletionPreview"];

export interface WorkspaceSettingsQueryAPI {
  getWorkspaceTeam(workspaceId: string, signal: AbortSignal): Promise<WorkspaceTeam>;
  getWorkspaceSettings(workspaceId: string, signal: AbortSignal): Promise<WorkspaceSettings>;
  getWorkspaceDeletionPreview(
    workspaceId: string,
    signal: AbortSignal,
  ): Promise<WorkspaceDeletionPreview>;
}

export const workspaceSettingsQueryKeys = {
  team: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "team"),
  deletionPreview: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "deletion-preview"),
  settings: openPostBootstrapQueryKeys.workspaceSettings,
};

export function workspaceTeamQueryOptions(
  api: Pick<WorkspaceSettingsQueryAPI, "getWorkspaceTeam">,
  workspaceId: string,
) {
  const queryKey = workspaceSettingsQueryKeys.team(workspaceId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getWorkspaceTeam(workspaceId, signal),
  };
}

export function workspaceSettingsQueryOptions(
  api: Pick<WorkspaceSettingsQueryAPI, "getWorkspaceSettings">,
  workspaceId: string,
) {
  const queryKey = workspaceSettingsQueryKeys.settings(workspaceId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getWorkspaceSettings(workspaceId, signal),
  };
}

export function workspaceDeletionPreviewQueryOptions(
  api: Pick<WorkspaceSettingsQueryAPI, "getWorkspaceDeletionPreview">,
  workspaceId: string,
) {
  const queryKey = workspaceSettingsQueryKeys.deletionPreview(workspaceId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getWorkspaceDeletionPreview(workspaceId, signal),
  };
}
