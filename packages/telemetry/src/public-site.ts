import { googleTagHost } from "./google-analytics";
import {
  configureTelemetry,
  telemetryPreferenceCookie,
  visitorNeedsConsent,
  type TelemetrySurface,
} from "./index";

/** The Google Analytics stream of postmovo.com. The ID is public: every visitor's browser sees it. */
export const publicSiteMeasurementID = "G-H60TF2H2BG";

/**
 * Measures the website and the documentation, on postmovo.com only: a preview, a local build or a
 * copy of this repository must not count as visits.
 */
export async function configurePublicSiteTelemetry(
  surface: Extract<TelemetrySurface, "marketing" | "docs">,
): Promise<void> {
  const enabled = window.location.hostname === "postmovo.com";
  const undecided = !document.cookie.includes(`${telemetryPreferenceCookie}=`);
  configureTelemetry({
    enabled,
    projectToken: publicSiteMeasurementID,
    apiHost: googleTagHost,
    environment: "production",
    edition: "public",
    surface,
    defaultPreference:
      enabled && undecided && !(await visitorNeedsConsent()) ? "persistent" : undefined,
  });
}
