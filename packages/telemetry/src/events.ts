export interface TelemetryEventMap {
  "marketing cta clicked": {
    action: "signup" | "pricing" | "docs" | "tool" | "github";
    placement: "navigation" | "footer" | "page";
    target: string;
  };
  "signup started": Record<string, never>;
  /** A new account sees its first page. */
  "welcome opened": Record<string, never>;
  "checkout opened": {
    billing_period: "monthly" | "yearly";
    plan_id: "essentials" | "team" | "agency";
  };
  /** Someone leaves for the store that has the phone app. */
  "store opened": { store: "app_store" | "google_play" };
  "docs search used": { result_count?: number };
  "docs code copied": { language?: string };
  "docs page rated": { helpful: boolean; page: string };
}

export type TelemetryEventName = keyof TelemetryEventMap;

const eventPropertyAllowlists: Record<TelemetryEventName, readonly string[]> = {
  "marketing cta clicked": ["action", "placement", "target"],
  "signup started": [],
  "welcome opened": [],
  "checkout opened": ["billing_period", "plan_id"],
  "store opened": ["store"],
  "docs search used": ["result_count"],
  "docs code copied": ["language"],
  "docs page rated": ["helpful", "page"],
};

/** The properties of an event that may leave the browser, or null when one of them may not. */
export function allowlistedEventProperties(
  name: TelemetryEventName,
  properties: Record<string, unknown>,
): Record<string, unknown> | null {
  if (!Object.hasOwn(eventPropertyAllowlists, name)) return null;
  const allowlist = eventPropertyAllowlists[name];
  if (Object.keys(properties).some((key) => !allowlist.includes(key))) return null;
  if (Object.values(properties).some(containsSensitiveValue)) return null;
  return Object.fromEntries(Object.entries(properties).filter(([, value]) => value !== undefined));
}

function containsSensitiveValue(value: unknown): boolean {
  return (
    typeof value === "string" &&
    /(?:https?:\/\/|\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b|(?:token|secret|password|authorization)=|^eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$)/iu.test(
      value,
    )
  );
}
