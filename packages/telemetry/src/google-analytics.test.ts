import { describe, expect, it, vi } from "vitest";
import { consentNeeded, visitorNeedsConsent } from "./consent-region";
import {
  campaignQuery,
  createGoogleAnalytics,
  googleEventName,
  isGoogleAnalyticsID,
  safeReferrer,
} from "./google-analytics";

const id = "G-TEST123456";

function analytics(surface: "marketing" | "app", persistence = "localStorage+cookie") {
  const host = {
    location: { origin: "https://postmovo.com" },
    document: { title: "A page" },
  } as unknown as Parameters<typeof createGoogleAnalytics>[0] & Record<string, unknown>;
  const loadScript = vi.fn();
  const sdk = createGoogleAnalytics(host, loadScript);
  sdk.init(id, { persistence });
  sdk.register({ surface });
  const calls = () => ((host!.dataLayer ?? []) as ArrayLike<unknown>[]).map((c) => Array.from(c));
  const events = () => calls().filter(([kind]) => kind === "event");
  return { sdk, host: host!, loadScript, calls, events };
}

describe("Google Analytics adapter", () => {
  it("measures a page without its query string and without advertising", () => {
    const { sdk, loadScript, calls, events } = analytics("marketing");
    sdk.capture("$pageview", { path: "/pricing" });
    sdk.capture("$pageview", { path: "/contact" });

    expect(loadScript).toHaveBeenCalledExactlyOnceWith(
      `https://www.googletagmanager.com/gtag/js?id=${id}`,
    );
    expect(calls()[0]).toEqual([
      "consent",
      "default",
      {
        ad_storage: "denied",
        ad_user_data: "denied",
        ad_personalization: "denied",
        analytics_storage: "granted",
      },
    ]);
    expect(events().map(([, name]) => name)).toEqual(["page_view", "page_view"]);
    const addresses = ["https://postmovo.com/pricing", "https://postmovo.com/contact"];
    const location = ([, , fields]: unknown[]) =>
      (fields as { page_location: string }).page_location;
    expect(events().map(location)).toEqual(addresses);
    // Google's tag ignores the page's own configuration, so all of it must be set before it starts.
    const settings = calls().filter(([kind]) => kind === "set");
    expect(
      settings.map(([, fields]) => (fields as { page_location: string }).page_location),
    ).toEqual(addresses);
    expect(settings[0]![1]).toMatchObject({ send_page_view: false, allow_google_signals: false });
    const order = calls().map(([kind]) => kind);
    expect(order.indexOf("set")).toBeLessThan(order.indexOf("js"));
  });

  it("keeps cookies off for cookie-free analytics", () => {
    const { sdk, calls } = analytics("marketing", "memory");
    sdk.capture("$pageview", { path: "/" });
    expect(calls()[0]![2]).toMatchObject({ analytics_storage: "denied" });
  });

  it("never loads or measures inside the workspace", () => {
    const { sdk, host, loadScript, events } = analytics("app");
    sdk.capture("$pageview", { path: "/calendar" });
    sdk.capture("publication publish requested", { account_count: 2 });
    expect(loadScript).not.toHaveBeenCalled();
    expect(events()).toEqual([]);

    sdk.capture("$pageview", { path: "/onboarding" });
    sdk.capture("welcome opened");
    expect(events().map(([, name]) => name)).toEqual(["page_view", "sign_up"]);

    sdk.capture("$pageview", { path: "/calendar" });
    sdk.capture("publication publish requested", { account_count: 2 });
    expect(events()).toHaveLength(2);
    expect(host[`ga-disable-${id}`]).toBe(true);
  });

  it("delivers a sign-up that happened before its page view", () => {
    const { sdk, events } = analytics("app");
    sdk.capture("publication publish requested", { account_count: 2 });
    sdk.capture("welcome opened");
    expect(events()).toEqual([]);
    sdk.capture("$pageview", { path: "/onboarding" });
    expect(events().map(([, name]) => name)).toEqual(["page_view", "sign_up"]);
  });

  it("stops at once when the visitor declines", () => {
    const { sdk, host, events } = analytics("marketing");
    sdk.capture("$pageview", { path: "/" });
    sdk.opt_out_capturing();
    sdk.capture("marketing cta clicked", { action: "signup" });
    expect(host[`ga-disable-${id}`]).toBe(true);
    expect(events()).toHaveLength(1);
  });

  it("keeps campaign parameters only, and drops values that look personal", () => {
    expect(
      campaignQuery("?utm_source=chatgpt.com&utm_medium=referral&token=abc&utm_term=a@b.com"),
    ).toBe("?utm_source=chatgpt.com&utm_medium=referral");
    expect(safeReferrer("https://www.reddit.com/r/saas/?token=1#x")).toBe(
      "https://www.reddit.com/r/saas/",
    );
    expect(safeReferrer("")).toBe("");
  });

  it("uses event names Google accepts", () => {
    expect(googleEventName("marketing cta clicked", { action: "signup" })).toBe("cta_signup");
    expect(googleEventName("signup started", {})).toBe("sign_up_start");
    expect(googleEventName("docs page rated", {})).toBe("docs_page_rated");
  });

  it("tells its IDs from PostHog tokens", () => {
    expect(isGoogleAnalyticsID(id)).toBe(true);
    expect(isGoogleAnalyticsID("phc_test")).toBe(false);
    expect(isGoogleAnalyticsID(undefined)).toBe(false);
  });
});

describe("consent region", () => {
  const trace =
    (body: string, ok = true) =>
    async () =>
      ({ ok, text: async () => body }) as Response;

  it("asks in the EEA, the United Kingdom, Switzerland and unknown places", async () => {
    for (const country of ["DE", "GB", "CH", "NO", "XX", "T1", undefined]) {
      expect(consentNeeded(country), String(country)).toBe(true);
    }
    expect(consentNeeded("US")).toBe(false);
    expect(consentNeeded("TW")).toBe(false);
    expect(await visitorNeedsConsent(trace("ip=1.2.3.4\nloc=FR\ntls=1"))).toBe(true);
    expect(await visitorNeedsConsent(trace("ip=1.2.3.4\nloc=US\ntls=1"))).toBe(false);
  });

  it("asks when the country cannot be read", async () => {
    expect(await visitorNeedsConsent(trace("<!doctype html>"))).toBe(true);
    expect(await visitorNeedsConsent(trace("loc=US", false))).toBe(true);
    expect(await visitorNeedsConsent(() => Promise.reject(new Error("offline")))).toBe(true);
  });
});
