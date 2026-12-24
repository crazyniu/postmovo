import {
  allowlistedEventProperties,
  type TelemetryEventMap,
  type TelemetryEventName,
} from "./events";
import {
  clearGoogleAnalyticsCookies,
  createGoogleAnalytics,
  isGoogleAnalyticsID,
  type Analytics,
  type TelemetrySurface,
} from "./google-analytics";

export * from "./chunk-recovery";
export { visitorNeedsConsent } from "./consent-region";
export type { TelemetryEventMap, TelemetryEventName } from "./events";
export { measuredAppRoute, type TelemetrySurface } from "./google-analytics";

export type TelemetryPreference = "persistent" | "cookieless" | "off";
export type TelemetryPreferenceStatus = TelemetryPreference | "undecided" | "unavailable";

export const telemetryConsentCopy = {
  title: "Cookies",
  description:
    "We use Google Analytics cookies to see how people find and use PostMovo. No ads or session recordings.",
  allowLabel: "Accept",
  offLabel: "Decline",
  optionsLabel: "More options",
  cookielessLabel: "Use cookie-free analytics",
  cookielessDescription:
    "We can count basic activity without analytics cookies or a personal profile.",
  privacyLabel: "Details",
  closeLabel: "Close",
} as const;

export const telemetryPreferenceCookie = "openpost_analytics";
export const telemetryPreferencesEvent = "openpost:telemetry-preferences";

export interface TelemetryConfig {
  /** The Google Analytics stream. Without one nothing is measured and nobody is asked. */
  measurementID?: string | undefined;
  surface: TelemetrySurface;
  /** Used until the visitor chooses, where the law does not ask for a yes first. */
  defaultPreference?: TelemetryPreference | undefined;
}

export interface TelemetryPreferenceStore {
  read(): TelemetryPreference | null;
  write(preference: TelemetryPreference): void;
  privacySignalEnabled(): boolean;
  clearCookies(measurementID: string): void;
  reload(): void;
}

const maxPending = 100;
const telemetryPreferenceVersion = "v1";
const telemetryPreferenceMaxAgeSeconds = 365 * 24 * 60 * 60;

const browserPreferenceStore: TelemetryPreferenceStore = {
  read: readBrowserPreference,
  write: writeBrowserPreference,
  privacySignalEnabled: browserPrivacySignalEnabled,
  clearCookies: clearGoogleAnalyticsCookies,
  reload: () => window.location.reload(),
};

/** Counts visits and a few named events, as far as the visitor and the browser allow it. */
export class BrowserTelemetry {
  private config: TelemetryConfig | null = null;
  private analytics: Analytics | null = null;
  private preference: TelemetryPreferenceStatus = "unavailable";
  private listeners = new Set<(preference: TelemetryPreferenceStatus) => void>();
  private currentPath: string | null = null;
  // What happens before the configuration is known waits here, and is dropped without consent.
  private pending: ((analytics: Analytics) => void)[] = [];

  constructor(
    private readonly create: (
      measurementID: string,
      options: { surface: TelemetrySurface; cookies: boolean },
    ) => Analytics = createGoogleAnalytics,
    private readonly store: TelemetryPreferenceStore = browserPreferenceStore,
  ) {}

  configure(config: TelemetryConfig): void {
    const measurementID = config.measurementID?.trim();
    this.config = { ...config, measurementID };
    if (!isGoogleAnalyticsID(measurementID)) {
      this.stop();
      this.setStatus("unavailable");
      return;
    }
    this.apply(
      this.store.privacySignalEnabled()
        ? "off"
        : (this.store.read() ?? config.defaultPreference ?? "undecided"),
    );
  }

  capture<Name extends TelemetryEventName>(name: Name, properties: TelemetryEventMap[Name]): void {
    const allowed = allowlistedEventProperties(name, properties as Record<string, unknown>);
    if (allowed) this.send((analytics) => analytics.event(name, allowed));
  }

  capturePageView(pathname: string): void {
    const path = cleanPath(pathname);
    this.currentPath = path;
    this.send((analytics) => analytics.pageView(path));
  }

  preferenceStatus(): TelemetryPreferenceStatus {
    return this.preference;
  }

  setPreference(wanted: TelemetryPreference): void {
    if (this.preference === "unavailable") return;
    const preference = this.store.privacySignalEnabled() ? "off" : wanted;
    this.store.write(preference);
    if (preference === this.preference) return;
    const running = this.analytics !== null;
    this.apply(preference);
    // Google's tag reads its consent once, when it starts.
    if (running) this.store.reload();
  }

  subscribePreference(listener: (preference: TelemetryPreferenceStatus) => void): () => void {
    this.listeners.add(listener);
    listener(this.preference);
    return () => this.listeners.delete(listener);
  }

  private apply(preference: TelemetryPreference | "undecided"): void {
    const { measurementID, surface } = this.config!;
    if (preference === "off" || preference === "undecided") this.stop();
    if (preference === "off" || preference === "cookieless")
      this.store.clearCookies(measurementID!);
    this.setStatus(preference);
    if (preference === "off" || preference === "undecided" || this.analytics) return;
    const analytics = this.create(measurementID!, {
      surface,
      cookies: preference === "persistent",
    });
    this.analytics = analytics;
    const pending = this.pending.splice(0);
    if (pending.length > 0) for (const send of pending) send(analytics);
    // Consent given later counts from the page the visitor is on now.
    else if (this.currentPath) analytics.pageView(this.currentPath);
  }

  private send(action: (analytics: Analytics) => void): void {
    if (this.analytics) action(this.analytics);
    else if (!this.config && this.pending.length < maxPending) this.pending.push(action);
  }

  private stop(): void {
    this.analytics?.stop();
    this.analytics = null;
    this.pending = [];
  }

  private setStatus(preference: TelemetryPreferenceStatus): void {
    this.preference = preference;
    for (const listener of this.listeners) listener(preference);
  }
}

const telemetry = new BrowserTelemetry();

export function configureTelemetry(config: TelemetryConfig): void {
  if (typeof window !== "undefined") telemetry.configure(config);
}

export function captureTelemetryEvent<Name extends TelemetryEventName>(
  name: Name,
  ...[properties]: TelemetryEventMap[Name] extends Record<string, never>
    ? [properties?: TelemetryEventMap[Name]]
    : [properties: TelemetryEventMap[Name]]
): void {
  if (typeof window !== "undefined")
    telemetry.capture(name, properties ?? ({} as TelemetryEventMap[Name]));
}

export function captureTelemetryPageView(pathname: string): void {
  if (typeof window !== "undefined") telemetry.capturePageView(pathname);
}

export function getTelemetryPreference(): TelemetryPreferenceStatus {
  return telemetry.preferenceStatus();
}

export function setTelemetryPreference(preference: TelemetryPreference): void {
  telemetry.setPreference(preference);
}

export function subscribeTelemetryPreference(
  listener: (preference: TelemetryPreferenceStatus) => void,
): () => void {
  return telemetry.subscribePreference(listener);
}

export function openTelemetryPreferences(): void {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new CustomEvent(telemetryPreferencesEvent));
}

function readBrowserPreference(): TelemetryPreference | null {
  if (typeof document === "undefined") return null;
  const encoded = document.cookie
    .split(";")
    .map((part) => part.trim())
    .find((part) => part.startsWith(`${telemetryPreferenceCookie}=`))
    ?.slice(telemetryPreferenceCookie.length + 1);
  if (!encoded) return null;
  const [version, preference, ...extra] = decodeURIComponent(encoded).split(":");
  if (version !== telemetryPreferenceVersion || extra.length > 0) return null;
  return preference === "persistent" || preference === "cookieless" || preference === "off"
    ? preference
    : null;
}

function writeBrowserPreference(preference: TelemetryPreference): void {
  const attributes = [
    `${telemetryPreferenceCookie}=${encodeURIComponent(`${telemetryPreferenceVersion}:${preference}`)}`,
    "Path=/",
    `Max-Age=${telemetryPreferenceMaxAgeSeconds}`,
    "SameSite=Lax",
  ];
  if (window.location.protocol === "https:") attributes.push("Secure");
  const domain = sharedCookieDomain(window.location.hostname);
  if (domain) attributes.push(`Domain=${domain}`);
  document.cookie = attributes.join("; ");
}

/** Whether the browser asks not to be tracked. */
export function browserPrivacySignalEnabled(): boolean {
  if (typeof navigator === "undefined") return false;
  const privacyNavigator = navigator as Navigator & {
    globalPrivacyControl?: boolean;
    msDoNotTrack?: string;
  };
  return (
    privacyNavigator.globalPrivacyControl === true ||
    [privacyNavigator.doNotTrack, privacyNavigator.msDoNotTrack].some((value) => value === "1")
  );
}

/** The website, the documentation and the app share one choice. */
function sharedCookieDomain(hostname: string): string | undefined {
  return hostname === "postmovo.com" || hostname.endsWith(".postmovo.com")
    ? ".postmovo.com"
    : undefined;
}

function cleanPath(pathname: string): string {
  try {
    return new URL(pathname, "https://postmovo.invalid").pathname;
  } catch {
    return "/";
  }
}
