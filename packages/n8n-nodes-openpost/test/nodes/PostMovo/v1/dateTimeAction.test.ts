import { describe, expect, test } from "bun:test";
import { PostMovoV1 } from "../../../../nodes/PostMovo/v1/PostMovoV1.node";

function create(scheduledAt: string, timeZone = "America/New_York") {
  const calls: Array<{ method: string; url: string; body?: unknown }> = [];
  const parameters: Record<string, unknown> = {
    resource: "post",
    operation: "create",
    workspaceId: "ws-1",
    sourceText: "Hello",
    scheduledAt,
  };
  const memory = {};
  const context = {
    getInputData: () => [{ json: {} }],
    getCredentials: async () => ({ baseUrl: "https://postmovo.example" }),
    getNodeParameter: (name: string, _item: number, fallback: unknown) =>
      parameters[name] ?? fallback,
    getTimezone: () => timeZone,
    getContext: () => memory,
    getWorkflowDataProxy: () => ({ $runIndex: 0 }),
    getNode: () => ({ name: "PostMovo" }),
    continueOnFail: () => false,
    helpers: {
      async httpRequestWithAuthentication(_type: string, options: any) {
        calls.push({ method: options.method, url: options.url, body: options.body });
        return { statusCode: 200, headers: {}, body: { id: "post-1", status: "draft" } };
      },
    },
  } as any;
  return { calls, run: () => new PostMovoV1().execute.call(context) };
}

describe("n8n local date picker validation before mutation", () => {
  test("a nonexistent daylight saving time is refused", async () => {
    const action = create("2027-03-14T02:30:00");
    await expect(action.run()).rejects.toThrow("does not exist");
    expect(action.calls).toEqual([]);
  });
  test("an invalid calendar date is refused", async () => {
    const action = create("2027-02-29T10:00:00");
    await expect(action.run()).rejects.toThrow("invalid");
    expect(action.calls).toEqual([]);
  });
  test("a valid date and an explicit offset are not changed incorrectly", async () => {
    const action = create("2027-03-14T03:30:00");
    await action.run();
    expect(action.calls[0].body).toMatchObject({ scheduled_at: "2027-03-14T07:30:00.000Z" });
    const explicit = create("2027-11-07T01:30:00-05:00");
    await explicit.run();
    expect(explicit.calls[0].body).toMatchObject({ scheduled_at: "2027-11-07T01:30:00-05:00" });
  });
});
