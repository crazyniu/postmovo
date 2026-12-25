import type { HttpClient } from "../client.js";
import type { EngagementPage, EngagementDetail, RefreshCapabilityOutcome } from "../types.js";

/** Filters selecting Inbox items. */
export interface InboxFilters {
  workspace_id: string;
  kind?: "comment" | "mention" | "review";
  platform?: string;
  account_id?: string;
  publication_id?: string;
  archived?: boolean;
  follow_up_only?: boolean;
}

/** Filters and paging for `inbox.list`. Follow `next_cursor` from the result via `cursor`. */
export interface InboxListQuery extends InboxFilters {
  /** Comma-separated channel IDs, as expected by the GET query. */
  account_ids?: string;
  include_own?: boolean;
  order?: "newest" | "oldest";
  unread_only?: boolean;
  limit?: number;
  cursor?: string;
}

/** Filters for marking matching items read across all pages. */
export interface InboxMarkReadInput extends InboxFilters {
  /** An array of channel IDs, as expected by the POST JSON body. */
  account_ids?: string[];
}

/**
 * Input for `inbox.act`. Reuse the same `client_operation_id` when resending an interrupted action, or a reply can post twice.
 */
export interface InboxActionInput {
  workspace_id: string;
  action: "reply" | "comment" | "delete_reply" | "hide" | "unhide" | "delete" | "like" | "unlike";
  message?: string;
  client_operation_id: string;
}

/**
 * Stored Inbox activity such as comments, mentions, and reviews. See {@link https://postmovo.com/docs/automate/sdk#read-inbox-activity}.
 */
export class Inbox {
  constructor(private readonly http: HttpClient) {}

  /** Lists saved Inbox items. Reads saved state only; use `refresh` to collect new activity. */
  async list(query: InboxListQuery): Promise<EngagementPage> {
    return (await this.http.get("/api/v1/engagement", { query: { ...query } })) as EngagementPage;
  }

  /** Returns one Inbox item with its detail. */
  async get(workspaceId: string, itemId: string): Promise<EngagementDetail> {
    return (await this.http.get(`/api/v1/engagement/${encodeURIComponent(itemId)}`, {
      query: { workspace_id: workspaceId },
    })) as EngagementDetail;
  }

  /** Queues a new collection of Inbox activity. */
  async refresh(workspaceId: string): Promise<RefreshCapabilityOutcome> {
    return (await this.http.post("/api/v1/engagement/refresh", {
      workspace_id: workspaceId,
    })) as RefreshCapabilityOutcome;
  }

  /** Updates read, archive and follow-up flags independently by item ID. */
  async setState(input: {
    workspace_id: string;
    ids: string[];
    read?: boolean;
    archived?: boolean;
    follow_up?: boolean;
  }): Promise<void> {
    await this.http.post("/api/v1/engagement/state", input);
  }

  /**
   * Marks all items matching the filters as read.
   * @returns The number of items updated.
   */
  async markRead(filters: InboxMarkReadInput): Promise<{ updated_count: number }> {
    return (await this.http.post("/api/v1/engagement/read", filters)) as { updated_count: number };
  }

  /**
   * Queues a durable action on an item, such as a reply. Wait for the returned job before replacing another review reply, then read the item to check its state.
   * @returns The job ID; pass it to `jobs.wait`.
   */
  async act(itemId: string, input: InboxActionInput): Promise<{ job_id: string }> {
    return (await this.http.post(
      `/api/v1/engagement/${encodeURIComponent(itemId)}/actions`,
      input,
    )) as { job_id: string };
  }
}
