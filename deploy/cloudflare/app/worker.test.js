import { expect, mock, test } from "bun:test";

mock.module("@cloudflare/containers", () => ({ Container: class {}, getContainer: () => {} }));
const { forwardedRequest, serverEnvironment } = await import("./worker.js");

test("a visitor cannot choose the client address or protocol the server trusts", () => {
  const forwarded = forwardedRequest(
    new Request("https://app.postmovo.com/login", {
      headers: {
        "CF-Connecting-IP": "203.0.113.7",
        "X-Forwarded-For": "10.0.0.1",
        "X-Forwarded-Proto": "http",
        "X-Real-IP": "10.0.0.1",
        Forwarded: "for=10.0.0.1",
      },
    }),
  );
  expect(forwarded.headers.get("X-Forwarded-For")).toBe("203.0.113.7");
  expect(forwarded.headers.get("X-Forwarded-Proto")).toBe("https");
  expect(forwarded.headers.has("X-Real-IP")).toBe(false);
  expect(forwarded.headers.has("Forwarded")).toBe(false);
});

test("only server settings reach the container", () => {
  expect(
    serverEnvironment({ OPENPOST_PORT: "8080", POSTMOVO_PLANS: "on", APP: {}, OTHER: "x" }),
  ).toEqual({ OPENPOST_PORT: "8080", POSTMOVO_PLANS: "on" });
});
