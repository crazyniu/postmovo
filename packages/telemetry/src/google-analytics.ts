// Google Analytics 4. Consent, privacy signals and the event allowlist are BrowserTelemetry's. Only
// what is written here leaves the browser: no advertising, no user ID, no errors, no query strings
// except the campaign parameters.

export type TelemetrySurface = "app" | "marketing" | "docs";

export interface Analytics {
  pageView(path: string): void;
  event(name: string, properties: Record<string, unknown>): void;
  stop(): void;
}

type Gtag = (...args: unknown[]) => void;
type AnalyticsWindow = Window & { dataLayer?: unknown[] } & Record<string, unknown>;

const googleTagHost = "https://www.googletagmanager.com";

export function isGoogleAnalyticsID(id: string | undefined): boolean {
  return /^G-[A-Z0-9]{6,}$/u.test(id ?? "");
}

const campaignParameters = [
  "utm_source",
  "utm_medium",
  "utm_campaign",
  "utm_content",
  "utm_term",
  "utm_id",
];

/** Where the visit came from. Read when the page loads, because in-site navigation drops it. */
const landing = {
  campaign: typeof location === "undefined" ? "" : campaignQuery(location.search),
  referrer: typeof document === "undefined" ? "" : safeReferrer(document.referrer),
};

export function campaignQuery(search: string): string {
  const kept = new URLSearchParams();
  for (const [name, value] of new URLSearchParams(search)) {
    // An address or a token in a campaign link is a mistake that must not reach the reports.
    if (campaignParameters.includes(name) && /^[\w .+|~:-]{1,100}$/u.test(value))
      kept.append(name, value);
  }
  const query = kept.toString();
  return query ? `?${query}` : "";
}

export function safeReferrer(referrer: string): string {
  try {
    const url = new URL(referrer);
    return `${url.origin}${url.pathname}`;
  } catch {
    return "";
  }
}

/**
 * The app holds customers' work, so Google Analytics sees only the way in: signing in, signing up,
 * paying and getting the phone app. Everywhere else in the app it is switched off.
 */
const appEntryRoutes = new Set(["/login", "/register", "/onboarding", "/subscribe", "/get-app"]);

export function measuredAppRoute(path: string): boolean {
  return appEntryRoutes.has(path);
}

// Google's own event names where it has one, so the standard reports understand them.
const eventNames: Record<string, string> = {
  "signup started": "sign_up_start",
  "welcome opened": "sign_up",
  "checkout opened": "begin_checkout",
  "docs search used": "search",
};

export function googleEventName(name: string, properties: Record<string, unknown>): string {
  if (name === "marketing cta clicked") return `cta_${String(properties.action)}`;
  return eventNames[name] ?? name.replaceAll(/[^a-z0-9]+/giu, "_").slice(0, 40);
}

/** How long Google's tag, once loaded, gets to send what was waiting for it. */
export const deliveryTime = 6000;

export function createGoogleAnalytics(
  measurementID: string,
  { surface, cookies }: { surface: TelemetrySurface; cookies: boolean },
  host: AnalyticsWindow = window as unknown as AnalyticsWindow,
  loadScript: (source: string, loaded: () => void) => void = appendScript,
): Analytics {
  let started = false;
  let landed = false;
  let delivered = false;
  // Whether the page on screen is measured; unknown before the first one.
  let measured: boolean | undefined;
  let page: Record<string, string> = {};
  // What happened while the tag was still loading is delivered before its page view.
  const early: [event: string, properties: Record<string, unknown>][] = [];

  const gtag: Gtag = function () {
    host.dataLayer ??= [];
    // gtag.js reads the `arguments` object itself; it ignores a plain array.
    // eslint-disable-next-line prefer-rest-params
    host.dataLayer.push(arguments);
  };
  const setEnabled = (enabled: boolean) => {
    host[`ga-disable-${measurementID}`] = !enabled;
  };

  function start(): void {
    if (started) return;
    started = true;
    gtag("consent", "default", {
      ad_storage: "denied",
      ad_user_data: "denied",
      ad_personalization: "denied",
      analytics_storage: cookies ? "granted" : "denied",
    });
    // Google's tag now brings its own configuration and ignores the one on the page. It would then
    // send a page view of its own with the full address, so everything is set before it starts.
    const settings = {
      ...page,
      send_page_view: false,
      allow_google_signals: false,
      allow_ad_personalization_signals: false,
      cookie_expires: 365 * 24 * 60 * 60,
      cookie_flags: "SameSite=Lax;Secure",
    };
    gtag("set", settings);
    gtag("js", new Date());
    gtag("config", measurementID, settings);
    loadScript(`${googleTagHost}/gtag/js?id=${encodeURIComponent(measurementID)}`, () => {
      setTimeout(() => {
        delivered = true;
        setEnabled(measured === true);
      }, deliveryTime);
    });
  }

  function pageView(path: string): void {
    measured = surface !== "app" || measuredAppRoute(path);
    // A new customer is on Home before Google's tag has loaded. Switched off by then, the tag
    // would drop the sign-up that waits for it.
    if (measured || !started || delivered) setEnabled(measured);
    if (!measured) return;
    page = {
      page_location: `${host.location.origin}${path}${landed ? "" : landing.campaign}`,
      page_title: surface === "app" ? path : host.document.title,
      ...(landed ? {} : { page_referrer: landing.referrer }),
    };
    landed = true;
    if (started) gtag("set", page);
    else start();
    send("page_view");
    for (const [event, properties] of early.splice(0)) sendEvent(event, properties);
  }

  // Every event names its page itself; `set` covers the events Google's tag sends on its own, such
  // as the time spent on a page. Without them it reads the full address bar.
  function send(name: string, properties: Record<string, unknown> = {}): void {
    gtag("event", name, { ...properties, ...page, send_to: measurementID });
  }

  function sendEvent(event: string, properties: Record<string, unknown>): void {
    send(googleEventName(event, properties), properties);
  }

  return {
    pageView,
    event(name, properties) {
      if (measured === false) return;
      if (started) sendEvent(name, properties);
      else if (early.length < 20) early.push([name, properties]);
    },
    stop() {
      measured = false;
      setEnabled(false);
    },
  };
}

function appendScript(source: string, loaded: () => void): void {
  const append = () => {
    const script = document.createElement("script");
    script.async = true;
    script.src = source;
    script.addEventListener("load", loaded, { once: true });
    document.head.append(script);
  };
  // Measuring must not compete with the page's own files.
  if (document.readyState === "complete") append();
  else window.addEventListener("load", append, { once: true });
}

/** Removes the cookies Google Analytics set, on this host and on the shared parent domain. */
export function clearGoogleAnalyticsCookies(measurementID: string): void {
  const names = ["_ga", `_ga_${measurementID.replace(/^G-/u, "")}`];
  const labels = window.location.hostname.split(".");
  const domains = labels.slice(0, -1).map((_, index) => labels.slice(index).join("."));
  for (const name of names) {
    document.cookie = `${name}=; Path=/; Max-Age=0`;
    for (const domain of domains) document.cookie = `${name}=; Path=/; Max-Age=0; Domain=${domain}`;
  }
}
