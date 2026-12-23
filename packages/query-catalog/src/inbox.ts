import { throwIfAborted } from "./caller-abort";
import type { components } from "@openpost/api-contract";
import type { QueryFunctionContext } from "@tanstack/query-core";
import { capturePublicationListCacheContext, seedPublicationDetail } from "./cache";
import { openPostWorkspaceKey } from "./keys";
import { liveQueryStaleTime, openPostQueryPolicy, queryStaleTime } from "./policies";

export type EngagementPage = components["schemas"]["EngagementPage"];
export type EngagementDetail = components["schemas"]["EngagementDetail"];
export type InboxSummary = components["schemas"]["InboxSummary"];
export type InboxPublication = components["schemas"]["PublicationResponse"];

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

export interface InboxPublicationSearch {
  readonly search?: string;
  readonly limit?: number;
}

export interface InboxPublicationPage {
  readonly items: InboxPublication[];
  readonly nextCursor: string;
}

export interface InboxQueryAPI {
  getEngagement(
    workspaceId: string,
    itemId: string,
    signal: AbortSignal,
  ): Promise<EngagementDetail>;
  listEngagement(
    workspaceId: string,
    filters: NormalizedEngagementFilters,
    cursor: string,
    signal: AbortSignal,
  ): Promise<EngagementPage>;
  listPublications(
    workspaceId: string,
    filters: NormalizedInboxPublicationSearch,
    cursor: string,
    signal: AbortSignal,
  ): Promise<InboxPublicationPage>;
}

export const inboxQueryKeys = {
  summary: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "inbox", "summary"),
  engagementDetail: (workspaceId: string, itemId: string) =>
    openPostWorkspaceKey(workspaceId, "engagement", "detail", itemId),
  engagementRoot: (workspaceId: string) => openPostWorkspaceKey(workspaceId, "engagement"),
  engagement: (workspaceId: string, filters: EngagementFilters) =>
    openPostWorkspaceKey(workspaceId, "engagement", normalizeEngagementFilters(filters)),
  publicationSearch: (workspaceId: string, filters: InboxPublicationSearch) =>
    openPostWorkspaceKey(
      workspaceId,
      "publications",
      "list",
      "inbox-search",
      normalizeInboxPublicationSearch(filters),
    ),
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

export function inboxPublicationsQueryOptions(
  api: Pick<InboxQueryAPI, "listPublications">,
  workspaceId: string,
  filters: InboxPublicationSearch,
) {
  const normalized = normalizeInboxPublicationSearch(filters);
  const queryKey = inboxQueryKeys.publicationSearch(workspaceId, normalized);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId),
    initialPageParam: "",
    queryFn: async ({
      client,
      pageParam,
      signal,
    }: QueryFunctionContext<typeof queryKey, string>) => {
      const listContext = capturePublicationListCacheContext(client, workspaceId);
      const result = await api.listPublications(workspaceId, normalized, pageParam, signal);
      throwIfAborted(signal);
      for (const publication of result.items) {
        seedPublicationDetail(client, publication, workspaceId, listContext);
      }
      return result;
    },
    getNextPageParam: (lastPage: InboxPublicationPage) => lastPage.nextCursor || undefined,
  };
}

export type NormalizedEngagementFilters = ReturnType<typeof normalizeEngagementFilters>;
export type NormalizedInboxPublicationSearch = ReturnType<typeof normalizeInboxPublicationSearch>;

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

export function normalizeInboxPublicationSearch(filters: InboxPublicationSearch) {
  return { search: filters.search?.trim() ?? "", limit: filters.limit ?? 50 } as const;
}

export function engagementDetailQueryOptions(
  api: Pick<InboxQueryAPI, "getEngagement">,
  workspaceId: string,
  itemId: string,
) {
  const queryKey = inboxQueryKeys.engagementDetail(workspaceId, itemId);
  return {
    ...openPostQueryPolicy(liveQueryStaleTime),
    queryKey,
    enabled: Boolean(workspaceId && itemId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getEngagement(workspaceId, itemId, signal),
  };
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
