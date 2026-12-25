import { expect, it, vi } from "vitest";
import { HttpClient } from "../client.js";
import { Inbox } from "./inbox.js";

it("sends several channels the way each inbox request takes them", async () => {
  const fetch = vi.fn(
    async (_url: string | URL | Request, _init?: RequestInit) =>
      new Response(JSON.stringify({ items: [], ids: [], updated_count: 0 }), {
        headers: { "Content-Type": "application/json" },
      }),
  );
  const inbox = new Inbox(
    new HttpClient({ baseUrl: "https://example.test", token: "test", fetch }),
  );
  const filters = { workspace_id: "ws-1", account_ids: ["account-1", "account-2"] };

  await inbox.list({ ...filters, include_own: true, order: "oldest" });
  await inbox.markRead(filters);
  await inbox.list({ workspace_id: "ws-1" });

  const query = (call: number) => new URL(String(fetch.mock.calls[call]![0])).search;
  expect(query(0)).toBe(
    "?workspace_id=ws-1&account_ids=account-1%2Caccount-2&include_own=true&order=oldest",
  );
  expect(JSON.parse(String(fetch.mock.calls[1]![1]?.body))).toEqual(filters);
  expect(query(2)).toBe("?workspace_id=ws-1");
});
