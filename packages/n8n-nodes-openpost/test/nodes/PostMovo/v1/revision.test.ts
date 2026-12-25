import { describe, expect, test } from "bun:test";

import { PostMovoV1 } from "../../../../nodes/PostMovo/v1/PostMovoV1.node";

async function schedule(expectedRevision: number) {
  const calls: Array<{ method: string; url: string; body?: unknown }> = [];
  const parameters: Record<string, unknown> = {
    resource: "post",
    operation: "schedule",
    postId: { __rl: true, mode: "list", value: "post-1" },
    expectedRevision,
  };
  const memory = {};
  const context = {
    getInputData: () => [{ json: {} }],
    getCredentials: async () => ({ baseUrl: "https://postmovo.example" }),
    getNodeParameter: (name: string, _item: number, fallback: unknown) =>
      parameters[name] ?? fallback,
    getTimezone: () => "UTC",
    getContext: () => memory,
    getWorkflowDataProxy: () => ({ $runIndex: 0 }),
    getNode: () => ({ name: "PostMovo" }),
    continueOnFail: () => false,
    helpers: {
      async httpRequestWithAuthentication(_type: string, options: any) {
        calls.push({ method: options.method, url: options.url, body: options.body });
        return { statusCode: 200, headers: {}, body: { id: "post-1", revision: 4 } };
      },
    },
  } as any;
  await new PostMovoV1().execute.call(context);
  return calls;
}

const post = "https://postmovo.example/api/v1/publications/post-1";

describe("the revision of a post action", () => {
  test("left at 0, is the post's latest one", async () => {
    expect(await schedule(0)).toEqual([
      { method: "GET", url: post, body: undefined },
      { method: "POST", url: `${post}/schedule`, body: { expected_revision: 4 } },
    ]);
  });

  test("given by the workflow, is sent as it is", async () => {
    expect(await schedule(2)).toEqual([
      { method: "POST", url: `${post}/schedule`, body: { expected_revision: 2 } },
    ]);
  });
});
