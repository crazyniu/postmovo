import type { components } from "@openpost/api-contract";
import type { InfiniteData, QueryFunctionContext } from "@tanstack/query-core";
import { openPostWorkspaceKey } from "./keys";
import { openPostQueryPolicy, queryStaleTime, refetchOldOnWindowFocus } from "./policies";

export type AnalyticsOverview = components["schemas"]["Overview"];
export type PublicationAnalytics = components["schemas"]["PostNumbers"];
export type AnalyticsRangeDays = 0 | 7 | 30 | 90 | 180 | 365;
export type AnalyticsSort =
  | "engagement"
  | "views"
  | "visibility"
  | "newest"
  | "likes"
  | "comments"
  | "engagement_rate";

export interface AnalyticsFilters {
  readonly days: AnalyticsRangeDays;
  readonly from?: string;
  readonly to?: string;
  readonly accountId?: string;
  readonly accountIds?: readonly string[];
  // PostMovo fork: content whose post carries any of these tags.
  readonly tagIds?: readonly string[];
  readonly sort?: AnalyticsSort;
  readonly limit?: number;
}

export interface AnalyticsQueryAPI {
  getAnalyticsOverview(
    workspaceId: string,
    filters: NormalizedAnalyticsFilters,
    cursor: string,
    signal: AbortSignal,
  ): Promise<AnalyticsOverview>;
  // PostMovo fork: the stored numbers of one post, channel by channel.
  getPublicationAnalytics(
    workspaceId: string,
    publicationId: string,
    signal: AbortSignal,
  ): Promise<PublicationAnalytics>;
}

export const analyticsQueryKeys = {
  all: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "analytics"),
  overview: (workspaceId: string, filters: AnalyticsFilters) =>
    openPostWorkspaceKey(workspaceId, "analytics", "overview", normalizeAnalyticsFilters(filters)),
  publication: (workspaceId: string, publicationId: string) =>
    openPostWorkspaceKey(workspaceId, "analytics", "publication", publicationId),
};

export function analyticsOverviewQueryOptions(
  api: Pick<AnalyticsQueryAPI, "getAnalyticsOverview">,
  workspaceId: string,
  filters: AnalyticsFilters,
) {
  const normalized = normalizeAnalyticsFilters(filters);
  const queryKey = analyticsQueryKeys.overview(workspaceId, normalized);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    refetchOnWindowFocus: refetchOldOnWindowFocus,
    queryKey,
    enabled: Boolean(workspaceId),
    initialPageParam: "",
    placeholderData: (
      previous: InfiniteData<AnalyticsOverview, string> | undefined,
      previousQuery: { queryKey: typeof queryKey } | undefined,
    ) => (previousQuery?.queryKey[3] === workspaceId ? previous : undefined),
    queryFn: ({ pageParam, signal }: QueryFunctionContext<typeof queryKey, string>) =>
      api.getAnalyticsOverview(workspaceId, normalized, pageParam, signal),
    getNextPageParam: (lastPage: AnalyticsOverview) => lastPage.content_next_cursor || undefined,
  };
}

export function publicationAnalyticsQueryOptions(
  api: Pick<AnalyticsQueryAPI, "getPublicationAnalytics">,
  workspaceId: string,
  publicationId: string,
) {
  const queryKey = analyticsQueryKeys.publication(workspaceId, publicationId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    refetchOnWindowFocus: refetchOldOnWindowFocus,
    queryKey,
    enabled: Boolean(workspaceId && publicationId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getPublicationAnalytics(workspaceId, publicationId, signal),
  };
}

export type NormalizedAnalyticsFilters = ReturnType<typeof normalizeAnalyticsFilters> & {
  readonly from?: string;
  readonly to?: string;
};

export function normalizeAnalyticsFilters(filters: AnalyticsFilters) {
  const accountIds = [
    ...new Set(
      [...(filters.accountIds ?? []), filters.accountId ?? ""]
        .map((id) => id.trim())
        .filter(Boolean),
    ),
  ].sort();
  const tagIds = [...new Set((filters.tagIds ?? []).map((id) => id.trim()).filter(Boolean))].sort();
  return {
    days: filters.days,
    ...(filters.from || filters.to ? { from: filters.from ?? "", to: filters.to ?? "" } : {}),
    accountId: accountIds.length === 1 ? (accountIds[0] ?? "") : "",
    accountIds,
    ...(tagIds.length ? { tagIds } : {}),
    sort: filters.sort ?? "engagement",
    limit: filters.limit ?? 50,
  } as const;
}
