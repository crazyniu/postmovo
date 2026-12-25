import { describe, expect, it, vi } from "vitest";
import { HttpClient } from "../client.js";
import { Inbox } from "./inbox.js";

function reply(body: unknown) {
  return new Response(JSON.stringify(body), { headers: { "Content-Type": "application/json" } });
}

describe("Inbox comment capabilities and filters", () => {
  it("exposes the action flags and sends the new list filters", async () => {
    const fetch = vi.fn(async () =>
      reply({
        items: [{ id: "item-1", can_comment_on_post: true, can_unhide: true, like_count: 4 }],
      }),
    );
    const inbox = new Inbox(
      new HttpClient({ baseUrl: "https://example.test", token: "test", fetch }),
    );
    const page = await inbox.list({
      workspace_id: "ws-1",
      account_ids: "account-1,account-2",
      include_own: true,
      order: "oldest",
    });
    const item = page.items?.[0]!;
    expect(item.can_comment_on_post).toBe(true);
    expect(item.can_unhide).toBe(true);
    expect(item.like_count).toBe(4);
    const [url] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    const params = new URL(url).searchParams;
    expect(params.get("account_ids")).toBe("account-1,account-2");
    expect(params.get("include_own")).toBe("true");
    expect(params.get("order")).toBe("oldest");
  });

  it("sends multiple channel IDs as an array when marking matching items read", async () => {
    const fetch = vi.fn(async () => reply({ updated_count: 2, ids: ["item-1", "item-2"] }));
    const inbox = new Inbox(
      new HttpClient({ baseUrl: "https://example.test", token: "test", fetch }),
    );
    await inbox.markRead({ workspace_id: "ws-1", account_ids: ["account-1", "account-2"] });
    const [, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
    expect(JSON.parse(String(init.body))).toEqual({
      workspace_id: "ws-1",
      account_ids: ["account-1", "account-2"],
    });
  });
});
