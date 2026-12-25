import { expect, mock, test } from "bun:test";

let container;
mock.module("@cloudflare/containers", () => ({
  Container: class {},
  getContainer: () => container,
}));
const {
  default: worker,
  askServer,
  forwardedRequest,
  PostmovoApp,
  serverEnvironment,
  settingsMark,
} = await import("./worker.js");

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
    serverEnvironment({
      GOMEMLIMIT: "700MiB",
      OPENPOST_PORT: "8080",
      POSTMOVO_PLANS: "on",
      APP: {},
      OTHER: "x",
    }),
  ).toEqual({ GOMEMLIMIT: "700MiB", OPENPOST_PORT: "8080", POSTMOVO_PLANS: "on" });
});

function app(settings, startedWith) {
  const stored = new Map(startedWith && [["started-with-settings", startedWith]]);
  const server = new PostmovoApp({}, settings);
  const calls = [];
  server.ctx = {
    storage: {
      get: async (key) => stored.get(key),
      put: async (key, value) => stored.set(key, value),
    },
    abort: () => calls.push("rebuild"),
  };
  server.stop = async () => calls.push("stop");
  return { server, calls };
}

test("a server restarts once when its settings changed", async () => {
  const old = await settingsMark({ OPENPOST_PORT: "8080" });
  const now = { OPENPOST_PORT: "8080", OPENPOST_PROVIDER_APPS: "[]" };
  const mark = await settingsMark(now);
  const { server, calls } = app(now, old);
  await server.applySettings(mark);
  expect(calls).toEqual(["stop"]);
  await server.onStart();
  await server.applySettings(mark);
  expect(calls).toEqual(["stop"]);
});

test("an object that still holds the old settings is rebuilt before the server restarts", async () => {
  const old = { OPENPOST_PORT: "8080" };
  const { server, calls } = app(old, await settingsMark(old));
  await server.applySettings(await settingsMark({ OPENPOST_PORT: "9090" }));
  expect(calls).toEqual(["rebuild"]);
});

test("the order of the settings does not matter, and their values are not readable", async () => {
  const mark = await settingsMark({ OPENPOST_A: "one", OPENPOST_B: "two" });
  expect(await settingsMark({ OPENPOST_B: "two", OPENPOST_A: "one" })).toBe(mark);
  expect(mark).toMatch(/^[0-9a-f]{64}$/);
});

const page = (init) => new Request("https://app.postmovo.com/login", init);
const down = () => new Response("Failed to start container: not listening", { status: 500 });

test("a page waits for the server that is starting", async () => {
  const answers = [down(), down(), new Response("ready")];
  const response = await askServer(page(), async () => answers.shift(), { pause: 1 });
  expect(await response.text()).toBe("ready");
});

const save = (init) => page({ method: "POST", body: '{"text":"Hello"}', ...init });
const sized = { headers: { "Content-Length": "16" } };

test("a change that never reached a server waits for the new one and arrives whole", async () => {
  for (const words of [
    "Failed to start container: the port did not open",
    "There is no Container instance available at this time.",
    "Error proxying request to container: the container is not listening in the TCP address 10.0.0.1:8080",
  ]) {
    const answers = [new Response(words, { status: 503 }), new Response(words, { status: 500 })];
    const send = async (request) => answers.shift() ?? new Response(await request.text());
    const response = await askServer(save(sized), send, { pause: 1 });
    expect(await response.text()).toBe('{"text":"Hello"}');
  }
});

test("a change that a server may have carried out is sent once", async () => {
  let sent = 0;
  const lost = () => new Response("Container suddenly disconnected, try again", { status: 500 });
  const send = async () => (sent++, lost());
  const response = await askServer(save(sized), send, { pause: 1 });
  expect([sent, response.status, response.headers.get("Retry-After")]).toEqual([1, 503, "5"]);
  expect((await response.json()).detail).toContain("updating");
});

test("a change too large to keep, or of unknown size, is sent once", async () => {
  for (const init of [{}, { headers: { "Content-Length": "2000000" } }]) {
    let sent = 0;
    const response = await askServer(save(init), async () => (sent++, down()), { pause: 1 });
    expect([sent, response.status]).toEqual([1, 503]);
  }
});

test("a connection that breaks without an answer never reaches the visitor as an error page", async () => {
  let sent = 0;
  const breaks = async () => {
    if (++sent === 1) throw new Error("Container connectivity was lost");
    return new Response("ready");
  };
  expect(await (await askServer(page(), breaks, { pause: 1 })).text()).toBe("ready");
  sent = 0;
  const change = await askServer(save(sized), breaks, { pause: 1 });
  expect([sent, change.status]).toEqual([1, 503]);
  expect((await change.json()).detail).toContain("updating");
});

test("the check of every minute asks for the app's own host and reports a server that is ill", async () => {
  const asked = [];
  let status = 200;
  container = {
    applySettings: async () => {},
    fetch: async (request) => (asked.push(request.url), new Response("", { status })),
  };
  const env = { OPENPOST_APP_URL: "https://app.postmovo.com" };
  await worker.scheduled({}, env);
  expect(asked).toEqual(["https://app.postmovo.com/api/v1/health"]);
  status = 500;
  await expect(worker.scheduled({}, env)).rejects.toThrow("500");
});

test("a page that waited too long tries again by itself", async () => {
  const request = page({ headers: { Accept: "text/html,*/*" } });
  const response = await askServer(request, async () => down(), { wait: 5, pause: 2 });
  expect(await response.text()).toContain('http-equiv="refresh"');
});

test("the server's own errors reach the visitor", async () => {
  const own = () => Response.json({ detail: "broken" }, { status: 500 });
  const response = await askServer(page(), async () => own(), { pause: 1 });
  expect(await response.json()).toEqual({ detail: "broken" });
});
