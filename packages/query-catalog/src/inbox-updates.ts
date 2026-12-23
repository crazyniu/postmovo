import type { QueryClient } from "@tanstack/query-core";
import { inboxQueryKeys } from "./inbox";

export interface InboxChangePage {
  cursor: string;
  reset: boolean;
  changes: readonly { revision: number; engagement_id?: string; deleted?: boolean }[];
}
export interface InboxUpdateAPI {
  inboxChanges(workspaceId: string, cursor: string, signal: AbortSignal): Promise<InboxChangePage>;
}
export interface InboxUpdateOptions {
  api: InboxUpdateAPI;
  queryClient: QueryClient;
  workspaceId: string;
  signal: AbortSignal;
  onError?: (error: unknown) => void;
}

// Only the foreground owner starts this loop. A new identity or view gets its
// own controller; old responses cannot write into its cache after cancellation.
export function startInboxUpdates(options: InboxUpdateOptions): () => void {
  const controller = new AbortController();
  const stop = () => controller.abort();
  if (options.signal.aborted) {
    stop();
    return stop;
  }
  options.signal.addEventListener("abort", stop, { once: true });
  const signal = controller.signal;
  const pause = (ms: number) =>
    new Promise<void>((resolve) => {
      if (signal.aborted) {
        resolve();
        return;
      }
      const done = () => {
        clearTimeout(timer);
        signal.removeEventListener("abort", done);
        resolve();
      };
      const timer = setTimeout(done, ms);
      signal.addEventListener("abort", done, { once: true });
    });
  async function updates() {
    let cursor = "";
    let failures = 0;
    while (!signal.aborted) {
      try {
        const page = await options.api.inboxChanges(options.workspaceId, cursor, signal);
        if (signal.aborted) return;
        reconcileInboxChanges(options.queryClient, options.workspaceId, page);
        cursor = page.cursor;
        failures = 0;
      } catch (error) {
        if (signal.aborted) return;
        options.onError?.(error);
        // A rejected credential stops the owner through its normal auth path.
        // Bounded backoff also prevents tight loops during server/provider loss.
        failures += 1;
        await pause(Math.min(30_000, 1_000 * 2 ** Math.min(failures - 1, 5)));
      }
    }
  }
  void updates();
  return () => {
    options.signal.removeEventListener("abort", stop);
    stop();
  };
}

// List filters depend on server-side search, account permission and unread
// state, so the server stays authoritative for their membership.
export function reconcileInboxChanges(
  client: QueryClient,
  workspaceId: string,
  page: InboxChangePage,
): void {
  if (!page.reset && !page.changes.length) return;
  void client.invalidateQueries({ queryKey: inboxQueryKeys.summary(workspaceId) });
  void client.invalidateQueries({ queryKey: inboxQueryKeys.engagementRoot(workspaceId) });
}
