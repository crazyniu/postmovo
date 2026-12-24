import { describe, expect, test } from "bun:test";
import type { IExecuteFunctions, INode } from "n8n-workflow";

import { formatPostMovoError, toPostMovoNodeError } from "../../../../nodes/PostMovo/v1/errors";
import { postMovoApiRequest } from "../../../../nodes/PostMovo/v1/transport/postMovoApiRequest";

const node: INode = {
  id: "1",
  name: "PostMovo",
  type: "postMovo",
  typeVersion: 1,
  position: [0, 0],
  parameters: {},
};

// The shape n8n 3 gives a refused request: its own error around the HTTP client's.
function refused(status: number, data: unknown, headers: Record<string, string> = {}): Error {
  const client = Object.assign(new Error(`Request failed with status code ${status}`), {
    response: { status, statusText: "", headers: { "x-request-id": "req-1", ...headers }, data },
  });
  return new Error("Bad request - please check your parameters", { cause: client });
}

describe("PostMovo node errors", () => {
  test("say what the server refused, in every shape n8n hands over", () => {
    const body = { title: "Bad Request", status: 400, detail: "scheduled time is in the past" };
    const want = "HTTP 400: scheduled time is in the past (X-Request-ID: req-1)";
    const older = Object.assign(new Error("400"), {
      response: { statusCode: 400, headers: { "X-Request-ID": "req-1" }, body },
    });

    expect(formatPostMovoError(refused(400, body))).toBe(want);
    expect(formatPostMovoError(refused(400, JSON.stringify(body)))).toBe(want);
    expect(formatPostMovoError(older)).toBe(want);
  });

  test("name the field a request got wrong", () => {
    const body = {
      detail: "validation failed",
      errors: [{ location: "body.scheduled_at", message: "expected string to be a date-time" }],
    };
    expect(formatPostMovoError(refused(422, body))).toBe(
      "HTTP 422: validation failed - body.scheduled_at: expected string to be a date-time (X-Request-ID: req-1)",
    );
  });

  test("are worded once, although two places report them", () => {
    const first = toPostMovoNodeError(node, refused(409, { detail: "The post changed." }));
    expect(toPostMovoNodeError(node, first)).toBe(first);
    expect(first.message).toBe("HTTP 409: The post changed. (X-Request-ID: req-1)");
  });

  test("a refusal is final, a busy server gets another try", async () => {
    let asked = 0;
    const context = (answers: (Error | { body: string })[]) => {
      asked = 0;
      const httpRequestWithAuthentication = async () => {
        const answer = answers[asked];
        asked += 1;
        if (answer instanceof Error) throw answer;
        return answer;
      };
      return {
        getNode: () => node,
        helpers: { httpRequestWithAuthentication },
      } as never as IExecuteFunctions;
    };
    const create = { method: "POST" as const, url: "https://example.com/api/v1/publications" };

    const no = refused(400, { detail: "No." });
    await expect(
      postMovoApiRequest(context([no, no, no]), create, { idempotency: "required" }),
    ).rejects.toThrow("HTTP 400: No.");
    expect(asked).toBe(1);

    const busy = refused(429, { detail: "Slow down." }, { "retry-after": "0" });
    const answer = await postMovoApiRequest(context([busy, { body: "saved" }]), create, {
      idempotency: "required",
    });
    expect(answer.body).toBe("saved");
    expect(asked).toBe(2);
  });
});
