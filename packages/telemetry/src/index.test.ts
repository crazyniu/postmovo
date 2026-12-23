import { describe, expect, it, vi } from "vitest";
import { BrowserTelemetry, type TelemetryPreference } from "./index";

const measurementID = "G-TEST123456";

function telemetry(stored: TelemetryPreference | null = null, privacySignal = false) {
  const sent: string[] = [];
  const store = {
    preference: stored,
    read: () => store.preference,
    write: vi.fn((value: TelemetryPreference) => {
      store.preference = value;
    }),
    privacySignalEnabled: () => privacySignal,
    clearCookies: vi.fn(),
    reload: vi.fn(),
  };
  const create = vi.fn((_id: string, _options: { surface: string; cookies: boolean }) => ({
    pageView: (path: string) => void sent.push(path),
    event: (name: string, properties: Record<string, unknown>) =>
      void sent.push(`${name} ${JSON.stringify(properties)}`),
    stop: () => void sent.push("stopped"),
  }));
  const subject = new BrowserTelemetry(create, store);
  const configure = (defaultPreference?: TelemetryPreference) =>
    subject.configure({ measurementID, surface: "marketing", defaultPreference });
  return { subject, store, create, sent, configure };
}

describe("BrowserTelemetry", () => {
  it("delivers what happened before the configuration arrived", () => {
    const { subject, sent, create, configure } = telemetry("persistent");
    subject.capturePageView("/pricing?token=abc#plans");
    subject.capture("signup started", {});
    configure();
    expect(create).toHaveBeenCalledExactlyOnceWith(measurementID, {
      surface: "marketing",
      cookies: true,
    });
    expect(sent).toEqual(["/pricing", "signup started {}"]);
  });

  it("sends nothing while the visitor has not chosen, and starts from the current page after", () => {
    const { subject, sent, create, configure } = telemetry();
    subject.capturePageView("/");
    configure();
    subject.capture("signup started", {});
    subject.capturePageView("/pricing");
    expect(subject.preferenceStatus()).toBe("undecided");
    expect(create).not.toHaveBeenCalled();

    subject.setPreference("persistent");
    expect(sent).toEqual(["/pricing"]);
  });

  it("starts at once where no consent is needed, and still follows a refusal", () => {
    const free = telemetry();
    free.configure("persistent");
    expect(free.subject.preferenceStatus()).toBe("persistent");
    for (const refused of [telemetry("off"), telemetry(null, true)]) {
      refused.configure("persistent");
      expect(refused.subject.preferenceStatus()).toBe("off");
      expect(refused.create).not.toHaveBeenCalled();
      expect(refused.store.clearCookies).toHaveBeenCalledWith(measurementID);
    }
  });

  it("counts without cookies when asked to", () => {
    const { create, store, configure } = telemetry("cookieless");
    configure();
    expect(create.mock.calls[0]![1]).toMatchObject({ cookies: false });
    expect(store.clearCookies).toHaveBeenCalledWith(measurementID);
  });

  it("stops, clears the cookies and reloads when the visitor withdraws", () => {
    const { subject, sent, store, configure } = telemetry("persistent");
    configure();
    subject.setPreference("off");
    subject.capturePageView("/contact");
    expect(sent).toEqual(["stopped"]);
    expect(store.preference).toBe("off");
    expect(store.clearCookies).toHaveBeenCalledWith(measurementID);
    expect(store.reload).toHaveBeenCalledOnce();
  });

  it("keeps a browser privacy signal above the visitor's click", () => {
    const { subject, store, configure } = telemetry(null, true);
    configure();
    subject.setPreference("persistent");
    expect(store.write).toHaveBeenCalledWith("off");
    expect(subject.preferenceStatus()).toBe("off");
  });

  it("neither asks nor measures without a Google Analytics stream", () => {
    const { subject, create } = telemetry("persistent");
    const seen: string[] = [];
    subject.subscribePreference((value) => seen.push(value));
    subject.configure({ measurementID: "phc_test", surface: "app" });
    subject.setPreference("persistent");
    subject.capturePageView("/login");
    expect(new Set(seen)).toEqual(new Set(["unavailable"]));
    expect(create).not.toHaveBeenCalled();
  });

  it("drops events that carry an unknown property, an address or a token", () => {
    const { subject, sent, configure } = telemetry("persistent");
    configure();
    const page = (value: string) => ({ helpful: true, page: value });
    subject.capture("docs page rated", { ...page("/docs"), email: "a" } as never);
    for (const value of ["https://example.com/a", "someone@example.com", "token=abc"])
      subject.capture("docs page rated", page(value));
    subject.capture("docs page rated", page("/docs/start"));
    expect(sent).toEqual(['docs page rated {"helpful":true,"page":"/docs/start"}']);
  });
});
