import { Container, getContainer } from "@cloudflare/containers";

const HEALTH_URL = "http://container/api/v1/health";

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

  onError(error) {
    console.error("PostMovo container failed", error);
    throw error;
  }
}

/** Every OPENPOST_ and POSTMOVO_ variable or secret of the Worker reaches the server. */
export function serverEnvironment(env) {
  return Object.fromEntries(
    Object.entries(env).filter(
      ([name, value]) => /^(OPENPOST|POSTMOVO)_/.test(name) && typeof value === "string",
    ),
  );
}

/** The server trusts this one client address, so nothing a visitor sends may survive in it. */
export function forwardedRequest(request) {
  const headers = new Headers(request.headers);
  for (const name of ["Forwarded", "X-Real-IP", "X-Forwarded-Host"]) headers.delete(name);
  headers.set("X-Forwarded-Proto", "https");
  headers.set("X-Forwarded-For", request.headers.get("CF-Connecting-IP") ?? "0.0.0.0");
  return new Request(request, { headers });
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.protocol === "http:") {
      url.protocol = "https:";
      return Response.redirect(url.toString(), 308);
    }
    return getContainer(env.APP).fetch(forwardedRequest(request));
  },

  // Starts the container again within a minute when it stopped.
  async scheduled(_event, env) {
    const response = await getContainer(env.APP).fetch(new Request(HEALTH_URL));
    await response.body?.cancel();
    if (!response.ok) throw new Error(`PostMovo health check returned ${response.status}`);
  },
};
