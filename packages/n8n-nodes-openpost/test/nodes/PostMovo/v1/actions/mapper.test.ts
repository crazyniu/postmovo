import { describe, expect, test } from "bun:test";

import {
  buildPostMovoRequest,
  findRequestMapper,
  retrySafety,
  shouldRetryPostMovo,
} from "../../../../../nodes/PostMovo/v1/actions/mapper";

describe("PostMovo request mapper", () => {
  test("maps native create post fields and default idempotency keys", () => {
    const mapper = findRequestMapper("post", "create");

    const request = buildPostMovoRequest({
      baseUrl: "https://example.com",
      mapper,
      itemIndex: 2,
      run: "run-1",
      parameters: {
        get(name, fallback) {
          return (
            (
              {
                workspaceId: "ws-1",
                title: "Launch",
                sourceText: "Ship it",
                contentProfile: "default",
                creationPreset: "post",
                accountIds: "acct-1, acct-2",
                mediaIds: "media-1",
                advancedJson: '{"goal":"announce"}',
              } as Record<string, unknown>
            )[name] ?? fallback
          );
        },
      },
    });

    expect(request.options.url).toBe("https://example.com/api/v1/publications");
    expect(request.options.headers?.["Idempotency-Key"]).toStartWith("n8n:post.create:");
    expect(request.options.body).toMatchObject({
      workspace_id: "ws-1",
      title: "Launch",
      source_text: "Ship it",
      content_profile: "default",
      creation_preset: "post",
      social_account_ids: ["acct-1", "acct-2"],
      media: [{ media_id: "media-1" }],
      goal: "announce",
    });
  });

  test("maps offset pagination without exposing an internal offset field", () => {
    const mapper = findRequestMapper("media", "getMany");
    const request = buildPostMovoRequest({
      baseUrl: "https://example.com",
      mapper,
      itemIndex: 0,
      run: "run-1",
      offset: 50,
      parameters: {
        get(name, fallback) {
          return ({ workspaceId: "ws-1", limit: 50 } as Record<string, unknown>)[name] ?? fallback;
        },
      },
    });
    expect(request.options.qs).toMatchObject({ workspace_id: "ws-1", limit: 50, offset: 50 });
  });

  test("does not retry an unprotected mutation after a lost response", () => {
    expect(shouldRetryPostMovo({ method: "POST", idempotency: "none" })).toBe(false);
    expect(shouldRetryPostMovo({ method: "PATCH", idempotency: "none" })).toBe(false);
    expect(shouldRetryPostMovo({ method: "GET", idempotency: "none" })).toBe(true);
    expect(shouldRetryPostMovo({ method: "POST", idempotency: "required" })).toBe(true);
    expect(shouldRetryPostMovo({ method: "POST", idempotency: "natural" })).toBe(true);
  });

  test("lets a check of a post run again and a change without a key not", () => {
    expect(retrySafety(findRequestMapper("post", "validate"))).toBe("natural");
    expect(retrySafety(findRequestMapper("post", "create"))).toBe("required");
    expect(retrySafety(findRequestMapper("trackedLink", "update"))).toBe("none");
  });

  test("retries naturally idempotent completion requests only for transient failures", () => {
    // Safety branch first: a mutation without an idempotency guarantee must not replay.
    expect(shouldRetryPostMovo({ method: "POST", statusCode: 503, idempotency: "none" })).toBe(
      false,
    );
    expect(shouldRetryPostMovo({ method: "POST", statusCode: 503, idempotency: "required" })).toBe(
      true,
    );
    expect(shouldRetryPostMovo({ method: "POST", statusCode: 503, idempotency: "natural" })).toBe(
      true,
    );
    expect(shouldRetryPostMovo({ method: "POST", statusCode: 409, idempotency: "natural" })).toBe(
      false,
    );
    expect(shouldRetryPostMovo({ method: "POST", statusCode: 500, idempotency: "required" })).toBe(
      false,
    );
    expect(shouldRetryPostMovo({ method: "GET", statusCode: 429, idempotency: "none" })).toBe(true);
  });
});

test("mention lookup sends the search in the GET query", () => {
  const mapper = findRequestMapper("account", "lookupMentions");
  const request = buildPostMovoRequest({
    baseUrl: "https://example.com",
    mapper,
    itemIndex: 0,
    run: "run-1",
    parameters: {
      get(name, fallback) {
        return name === "accountId" ? "account-1" : name === "query" ? "A & B" : fallback;
      },
    },
  });
  expect(request.options.url).toBe("https://example.com/api/v1/accounts/account-1/mentions");
  expect(request.options.qs).toEqual({ query: "A & B" });
  expect(request.options.body).toBeUndefined();
});

test("tracked link creation carries the retry identity in the body", () => {
  const fields = [
    { name: "workspaceId", apiName: "workspace_id", location: "path", body: false },
    { name: "destination", apiName: "destination", location: "body", body: true },
    { name: "tags", apiName: "tags", location: "body", body: true },
    { name: "targetsJson", apiName: "targets", location: "body", body: true },
  ];
  const mapper = {
    ...findRequestMapper("post", "create"),
    actionKey: "trackedLink.create",
    path: "/workspaces/{workspace_id}/links",
    fields,
  } as unknown as ReturnType<typeof findRequestMapper>;
  const build = (key?: string) =>
    buildPostMovoRequest({
      baseUrl: "https://example.com",
      mapper,
      itemIndex: 1,
      run: "run-1",
      parameters: {
        get(name, fallback) {
          const values: Record<string, unknown> = {
            workspaceId: "ws-1",
            destination: "https://example.com/a?utm_source=n8n",
            tags: "spring, launch",
            targetsJson: "[]",
            idempotencyKey: key,
          };
          return values[name] ?? fallback;
        },
      },
    }).options;

  expect(build().url).toBe("https://example.com/api/v1/workspaces/ws-1/links");
  expect(build().body).toEqual({
    request_id: expect.stringMatching(/^n8n:trackedLink\.create:[0-9a-f]{16}$/),
    links: [{ destination: "https://example.com/a?utm_source=n8n", tags: ["spring", "launch"] }],
  });
  expect(build("order-7").body).toMatchObject({ request_id: "order-7" });
});
