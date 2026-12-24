import type { ThemeScheme, ThemeSchemeManifest, ThemeTypographyRoleTokens } from "../contracts.js";
import { protectedEditorTokens } from "../protected.js";
import { LOOK_COLORS } from "./colors.js";

function text(
  weight: number,
  size: string,
  lineHeight: string,
  tracking: string,
): ThemeTypographyRoleTokens {
  return {
    family: "Geist Variable",
    fallbacks: ["Geist", "system-ui", "sans-serif"],
    weight,
    size,
    lineHeight,
    tracking,
  };
}

const EASE_OUT = "cubic-bezier(0.16, 1, 0.3, 1)";

/** Type, spacing, shape and motion are the same in light and dark. */
const structure: Omit<ThemeSchemeManifest, "colors" | "protectedEditor"> = {
  typography: {
    display: text(600, "clamp(2rem, 4vw, 3.5rem)", "1.05", "-0.035em"),
    title: text(600, "clamp(1.5rem, 2.5vw, 2rem)", "1.15", "-0.02em"),
    body: text(400, "0.875rem", "1.5", "0em"),
    label: text(600, "0.8125rem", "1.25", "0em"),
    metadata: text(500, "0.75rem", "1.35", "0.015em"),
    code: {
      ...text(400, "0.8125rem", "1.45", "0em"),
      family: "Geist Mono Variable",
      fallbacks: ["Geist Mono", "ui-monospace", "SFMono-Regular", "monospace"],
    },
  },
  spacing: {
    base: "0.25rem",
    controlHeight: "2rem",
    compactControlHeight: "2rem",
    touchTarget: "2.75rem",
    pageGutter: "0.75rem",
    sectionGap: "0.75rem",
    componentGap: "0.75rem",
  },
  shape: {
    // Buttons, fields, cards and dialogs are square; menu rows and small marks set 4px themselves.
    radius: "0rem",
    radiusSm: "0rem",
    radiusMd: "0rem",
    radiusLg: "0rem",
    radiusMedia: "0rem",
    radiusPill: "9999px",
    borderWidth: "1px",
    borderStyle: "solid",
  },
  elevation: {
    card: "none",
    popover: "0 12px 30px -18px oklch(0.18 0.02 55 / 0.38)",
    dialog: "0 24px 56px -28px oklch(0.18 0.02 55 / 0.48)",
    focalAction: "none",
  },
  motion: {
    press: { duration: "100ms", easing: EASE_OUT, distance: "1px", opacity: 1 },
    hover: { duration: "160ms", easing: EASE_OUT, distance: "0px", opacity: 1 },
    selection: { duration: "160ms", easing: EASE_OUT, distance: "0px", opacity: 1 },
    entry: { duration: "240ms", easing: EASE_OUT, distance: "0.5rem", opacity: 0 },
    exit: {
      duration: "160ms",
      easing: "cubic-bezier(0.4, 0, 1, 1)",
      distance: "0.25rem",
      opacity: 0,
    },
    loading: { duration: "900ms", easing: "linear", distance: "0px", opacity: 0.45 },
    pageTransition: { duration: "240ms", easing: EASE_OUT, distance: "0.75rem", opacity: 0 },
  },
  shell: {
    contentMaxWidth: "70rem",
    sidebarWidth: "15rem",
    headerHeight: "3.5rem",
    mobileNavigationHeight: "4.5rem",
  },
  parts: {
    controlGap: "0.5rem",
    panelPadding: "0.5rem",
    tableHeadHeight: "2.25rem",
    tableRowHeight: "3.25rem",
    cardWidth: "18.5rem",
    hourHeight: "3rem",
    drawerWidth: "28rem",
    drawerWideWidth: "42rem",
    drawerFullWidth: "84rem",
    settingsWidth: "48rem",
  },
};

/** The one look of the app. People choose between light and dark, nothing else. */
export const LOOK: Record<ThemeScheme, ThemeSchemeManifest> = {
  light: {
    ...structure,
    colors: LOOK_COLORS.light,
    protectedEditor: protectedEditorTokens("light"),
  },
  dark: { ...structure, colors: LOOK_COLORS.dark, protectedEditor: protectedEditorTokens("dark") },
};

/**
 * Which rules of `style.css` the look uses. The app's page template (`apps/web/src/app.html`)
 * carries these attributes on `<html>`, so they apply from the first paint.
 */
export const LOOK_ATTRIBUTES: Readonly<Record<`data-theme-${string}`, string>> = {
  "data-theme-button": "solid",
  "data-theme-link": "plain",
  "data-theme-tabs": "underline",
  "data-theme-navigation": "tonal",
  "data-theme-input": "outlined",
  "data-theme-select": "outlined",
  "data-theme-card": "outlined",
  "data-theme-table": "ruled",
  "data-theme-badge": "tonal",
  "data-theme-dialog": "flat",
  "data-theme-popover": "outlined",
  "data-theme-toast": "flat",
  "data-theme-switch": "solid",
  "data-theme-checkbox": "solid",
  "data-theme-radio": "solid",
  "data-theme-toolbar": "flat",
  "data-theme-empty-state": "plain",
  "data-theme-loading-state": "skeleton",
  "data-theme-editor-chrome": "neutral",
};
