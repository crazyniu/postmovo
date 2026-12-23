import { QueryClient } from "@tanstack/query-core";
import { describe, expect, it } from "vitest";
import { reconcileInboxChanges, startInboxUpdates } from "./inbox-updates";
import { inboxQueryKeys } from "./inbox";

describe("foreground inbox updates", () => {
  it("refreshes one workspace's comments and unread count when a comment changed", () => {
    const client = new QueryClient();
    const comments = inboxQueryKeys.engagement("ws", {});
    const summary = inboxQueryKeys.summary("ws");
    const other = inboxQueryKeys.engagement("other", {});
    for (const key of [comments, summary, other]) client.setQueryData<unknown>(key, {});
    const invalidated = () =>
      [comments, summary, other].map((key) => client.getQueryState(key)?.isInvalidated);

    reconcileInboxChanges(client, "ws", { cursor: "quiet", reset: false, changes: [] });
    expect(invalidated()).toEqual([false, false, false]);

    reconcileInboxChanges(client, "ws", {
      cursor: "next",
      reset: false,
      changes: [{ revision: 1, engagement_id: "comment" }],
    });
    expect(invalidated()).toEqual([true, true, false]);
    client.clear();
  });
  it("discards a response that arrives after its identity owner is cancelled", async () => {
    const client = new QueryClient();
    const comments = inboxQueryKeys.engagement("ws", {});
    client.setQueryData<unknown>(comments, {});
    const controller = new AbortController();
    let deliver: ((page: { cursor: string; reset: boolean; changes: [] }) => void) | undefined;
    const stop = startInboxUpdates({
      queryClient: client,
      workspaceId: "ws",
      signal: controller.signal,
      api: {
        inboxChanges: () =>
          new Promise((resolve) => {
            deliver = resolve;
          }),
      },
    });
    controller.abort();
    deliver?.({ cursor: "late", reset: true, changes: [] });
    await Promise.resolve();
    expect(deliver).toBeDefined();
    expect(client.getQueryState(comments)?.isInvalidated).toBe(false);
    stop();
    client.clear();
  });
});
