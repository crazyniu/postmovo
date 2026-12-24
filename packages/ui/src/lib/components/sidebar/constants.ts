export const SIDEBAR_COOKIE_NAME = "sidebar:state";
export const SIDEBAR_COOKIE_MAX_AGE = 60 * 60 * 24 * 365;
export const SIDEBAR_WIDTH = "16rem";
export const SIDEBAR_WIDTH_MOBILE = "18rem";
export const SIDEBAR_WIDTH_ICON = "3rem";
export const SIDEBAR_KEYBOARD_SHORTCUT = "b";

/** Whether the sidebar was left open on this device; open when nobody has folded it yet. */
export function storedSidebarOpen(
  cookies = typeof document === "undefined" ? "" : document.cookie,
) {
  return !cookies.split("; ").includes(`${SIDEBAR_COOKIE_NAME}=false`);
}
