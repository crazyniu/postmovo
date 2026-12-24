import { describe, expect, test } from "bun:test";

import { idempotencyKey, runName } from "../../../../../nodes/PostMovo/v1/actions/idempotency";

/** What n8n hands a node: its memory for the execution, and which round of a loop this is. */
const run = (memory: Record<string, unknown>, round = 0) =>
  runName({
    getContext: () => memory,
    getWorkflowDataProxy: () => ({ $runIndex: round }),
  } as unknown as Parameters<typeof runName>[0]);
const post = { workspace_id: "ws-1", source_text: "Ship it" };
const keyOf = (name: string, item = 0, request: unknown = post) =>
  idempotencyKey("", "post.create", name, item, request);

describe("the key of a request", () => {
  test("repeats when n8n tries the same run again", () => {
    const memory = {};
    expect(keyOf(run(memory))).toBe(keyOf(run(memory)));
  });

  test("is new for the next item, round of a loop, node and execution", () => {
    const memory = {};
    const keys = [
      keyOf(run(memory)),
      keyOf(run(memory), 1),
      keyOf(run(memory, 1)),
      keyOf(run({})),
      keyOf(run({})),
    ];
    expect(new Set(keys).size).toBe(keys.length);
  });

  test("is new when the text was corrected before trying again", () => {
    const name = run({});
    expect(keyOf(name, 0, { ...post, source_text: "Ship it now" })).not.toBe(keyOf(name));
  });

  test("fits every endpoint, and the person's own key goes out as written", () => {
    expect(keyOf(run({}))).toMatch(/^n8n:post\.create:[0-9a-f]{16}$/);
    expect(idempotencyKey(" order-7 ", "post.create", run({}), 0, post)).toBe("order-7");
  });
});
