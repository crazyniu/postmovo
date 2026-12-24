import { Container, getContainer } from "@cloudflare/containers";

const HEALTH_URL = "http://container/api/v1/health";
const STARTED_WITH = "started-with-settings";

/** Runs the PostMovo server (web and worker in one process) all the time. */
export class PostmovoApp extends Container {
  defaultPort = 8080;
  sleepAfter = "30m";
  pingEndpoint = "container/api/v1/health";

  constructor(ctx, env) {
    super(ctx, env);
    this.envVars = serverEnvironment(env);
  }

  // Scheduled posts need a running worker, so an idle container keeps running.
  async onActivityExpired() {}

  async onStart() {
    await this.ctx.storage.put(STARTED_WITH, await settingsMark(this.envVars));
  }

  /** A running server keeps the settings it started with, so newer ones need a restart. */
  async applySettings(mark) {
    // This object outlives a deployment: rebuild it when it still holds the old settings.
    if ((await settingsMark(this.envVars)) !== mark) this.ctx.abort("newer settings");
    else if ((await this.ctx.storage.get(STARTED_WITH)) !== mark) await this.stop();
  }

  onError(error) {
    console.error("PostMovo container failed", error);
    throw error;
  }
}

/** Every OPENPOST_ and POSTMOVO_ variable or secret of the Worker, and Go's memory limit, reach the server. */
export function serverEnvironment(env) {
  return Object.fromEntries(
    Object.entries(env).filter(
      ([name, value]) =>
        /^((OPENPOST|POSTMOVO)_|GOMEMLIMIT$)/.test(name) && typeof value === "string",
    ),
  );
}

/** Tells two sets of settings apart without keeping their values. */
export async function settingsMark(settings) {
  const text = JSON.stringify(Object.entries(settings).sort(([a], [b]) => (a < b ? -1 : 1)));
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

/** The server trusts this one client address, so nothing a visitor sends may survive in it. */
export function forwardedRequest(request) {
  const headers = new Headers(request.headers);
  for (const name of ["Forwarded", "X-Real-IP", "X-Forwarded-Host"]) headers.delete(name);
  headers.set("X-Forwarded-Proto", "https");
  headers.set("X-Forwarded-For", request.headers.get("CF-Connecting-IP") ?? "0.0.0.0");
  return new Request(request, { headers });
}

// What the container library answers itself while no server is running yet.
const NOT_RUNNING =
  /^(Failed to start container|There is no Container instance|Container suddenly disconnected|Error proxying request to container)/;
const RESTART_WAIT = 25_000;

/** True when the answer comes from the container library and not from the server. */
export async function serverIsRestarting(response) {
  if (response.status !== 500 && response.status !== 503) return false;
  if (!(response.headers.get("Content-Type") ?? "text/plain").startsWith("text/plain"))
    return false;
  return NOT_RUNNING.test(await response.clone().text());
}

/** Says that a new version is starting: a page that tries again by itself, or JSON for the app. */
export function restartingResponse(request) {
  const headers = { "Retry-After": "5", "Cache-Control": "no-store" };
  if (request.headers.get("Accept")?.includes("text/html")) {
    const page = `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><meta http-equiv="refresh" content="5"><title>PostMovo</title><body style="margin:0;min-height:100vh;display:grid;place-items:center;font:16px system-ui,sans-serif;text-align:center;color-scheme:light dark"><p>PostMovo is updating. This page opens by itself in a moment.</p>`;
    return new Response(page, {
      status: 503,
      headers: { ...headers, "Content-Type": "text/html; charset=utf-8" },
    });
  }
  const detail = "PostMovo is updating. Try again in a moment.";
  return Response.json(
    { title: "Service Unavailable", status: 503, detail },
    { status: 503, headers },
  );
}

/**
 * Asks the server. A read waits while a new version starts; a write is sent only once, because the
 * old server may have carried it out before it stopped.
 */
export async function askServer(request, send, { wait = RESTART_WAIT, pause = 1000 } = {}) {
  const repeatable = request.method === "GET" || request.method === "HEAD";
  const until = Date.now() + (repeatable ? wait : 0);
  for (;;) {
    const response = await send(repeatable ? request.clone() : request);
    if (!(await serverIsRestarting(response))) return response;
    if (Date.now() + pause > until) return restartingResponse(request);
    await new Promise((resolve) => setTimeout(resolve, pause));
  }
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.protocol === "http:") {
      url.protocol = "https:";
      return Response.redirect(url.toString(), 308);
    }
    return askServer(forwardedRequest(request), (sent) => getContainer(env.APP).fetch(sent));
  },

  // Starts the container again within a minute when it stopped or its settings changed.
  async scheduled(_event, env) {
    try {
      await getContainer(env.APP).applySettings(await settingsMark(serverEnvironment(env)));
    } catch (error) {
      console.warn("PostMovo is taking over newer settings", error);
    }
    const response = await getContainer(env.APP).fetch(new Request(HEALTH_URL));
    await response.body?.cancel();
    if (!response.ok) throw new Error(`PostMovo health check returned ${response.status}`);
  },
};
