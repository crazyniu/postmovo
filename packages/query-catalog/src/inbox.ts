import type { components } from "@openpost/api-contract";
import type { QueryFunctionContext } from "@tanstack/query-core";
import { openPostWorkspaceKey } from "./keys";
import { liveQueryStaleTime, openPostQueryPolicy } from "./policies";

export type EngagementPage = components["schemas"]["EngagementPage"];
export type InboxSummary = components["schemas"]["InboxSummary"];

export type EngagementKind = "comment" | "mention" | "review";

export type CommentTriageFilter =
  | "needs_reply"
  | "leads"
  | "questions"
  | "support"
  | "suspected_spam";
export interface EngagementFilters {
  readonly triageFilter?: CommentTriageFilter | undefined;
  readonly kind?: EngagementKind | undefined;
  readonly platform?: string;
  readonly accountId?: string;
  readonly publicationId?: string;
  readonly search?: string;
  readonly unreadOnly?: boolean;
  readonly followUpOnly?: boolean;
  readonly archived?: boolean;
  readonly limit?: number;
}

export interface InboxQueryAPI {
  listEngagement(
    workspaceId: string,
    filters: NormalizedEngagementFilters,
    cursor: string,
    signal: AbortSignal,
  ): Promise<EngagementPage>;
}

export const inboxQueryKeys = {
  summary: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "inbox", "summary"),
  engagementRoot: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "engagement"),
  engagement: (workspaceId: string, filters: EngagementFilters) =>
    openPostWorkspaceKey(workspaceId, "engagement", normalizeEngagementFilters(filters)),
};

export function engagementQueryOptions(
  api: Pick<InboxQueryAPI, "listEngagement">,
  workspaceId: string,
  filters: EngagementFilters,
) {
  const normalized = normalizeEngagementFilters(filters);
  const queryKey = inboxQueryKeys.engagement(workspaceId, normalized);
  return {
    ...openPostQueryPolicy(liveQueryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    initialPageParam: "",
    refetchOnWindowFocus: true,
    queryFn: ({ pageParam, signal }: QueryFunctionContext<typeof queryKey, string>) =>
      api.listEngagement(workspaceId, normalized, pageParam, signal),
    getNextPageParam: (lastPage: EngagementPage) => lastPage.next_cursor || undefined,
  };
}

export type NormalizedEngagementFilters = ReturnType<typeof normalizeEngagementFilters>;

export function normalizeEngagementFilters(filters: EngagementFilters) {
  return {
    kind: filters.kind,
    triageFilter: filters.triageFilter,
    platform: filters.platform?.trim() ?? "",
    accountId: filters.accountId?.trim() ?? "",
    publicationId: filters.publicationId?.trim() ?? "",
    search: filters.search?.trim() ?? "",
    unreadOnly: filters.unreadOnly ?? false,
    followUpOnly: filters.followUpOnly ?? false,
    archived: filters.archived ?? false,
    limit: filters.limit ?? 100,
  } as const;
}

export interface InboxSummaryQueryAPI {
  getInboxSummary(workspaceId: string, signal: AbortSignal): Promise<InboxSummary>;
}
export function inboxSummaryQueryOptions(api: InboxSummaryQueryAPI, workspaceId: string) {
  const queryKey = inboxQueryKeys.summary(workspaceId);
  return {
    ...openPostQueryPolicy(liveQueryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    refetchOnWindowFocus: true,
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getInboxSummary(workspaceId, signal),
  };
}
