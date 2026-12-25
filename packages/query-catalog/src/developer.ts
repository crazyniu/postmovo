import type { components } from "@openpost/api-contract";
import type { QueryFunctionContext } from "@tanstack/query-core";
import { openPostQueryPolicy, queryStaleTime } from "./policies";

export type APIToken = components["schemas"]["APITokenResponse"];

export interface DeveloperQueryAPI {
  listAPITokens(signal: AbortSignal): Promise<APIToken[]>;
}

const developerRoot = ["openpost", "v1", "developer"] as const;

export const developerQueryKeys = {
  all: developerRoot,
  apiTokens: () => [...developerRoot, "api-tokens"] as const,
};

export function apiTokensQueryOptions(api: Pick<DeveloperQueryAPI, "listAPITokens">) {
  const queryKey = developerQueryKeys.apiTokens();
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) => api.listAPITokens(signal),
  };
}
