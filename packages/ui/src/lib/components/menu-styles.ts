/**
 * One look for every menu surface, dropdown and context menu: shadcn-svelte's.
 *
 * - Content never grows past the space Bits measures for it; it scrolls inside
 *   only when the viewport cannot fit it, and Floating UI flips it first.
 * - The icon column is styled in `style.css` (`[data-menu-leading]`). A
 *   disabled row's reason is a hidden description (`[data-slot='menu-item-reason']`):
 *   it is announced after the row's name and shown as a hover tooltip, never
 *   as an inline line or as part of the name.
 */

const surface =
  "relative z-50 min-w-32 overflow-x-hidden overflow-y-auto overscroll-contain rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10 duration-100 outline-none data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:overflow-hidden data-closed:fade-out-0 data-closed:zoom-out-95";

export const menuContentClass = {
  dropdown: `${surface} max-h-(--bits-dropdown-menu-content-available-height) origin-(--bits-dropdown-menu-content-transform-origin)`,
  context: `${surface} max-h-(--bits-context-menu-content-available-height) origin-(--bits-context-menu-content-transform-origin)`,
} as const;

/**
 * A phone menu that rises from the bottom edge as a sheet. It keeps the menu
 * surface and rows; only placement and motion change.
 */
export const menuSheetContentClass = `${surface} fixed inset-x-0 bottom-0 max-h-[min(85dvh,40rem)] rounded-none rounded-t-xl px-2 pt-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] shadow-lg data-open:zoom-in-100 data-open:slide-in-from-bottom-10 data-closed:zoom-out-100 data-closed:slide-out-to-bottom-10`;

/** Sub-content height is capped by the same measured space as its parent. */
export const menuSubContentClass = {
  dropdown: `${menuContentClass.dropdown} w-auto max-w-[calc(100vw-1rem)] shadow-lg`,
  context: `${menuContentClass.context} shadow-lg`,
} as const;

/**
 * The highlight recolours a row's plain and muted text only. Anything with a colour
 * of its own, such as a network's icon, a picture's letter or a badge, keeps it.
 */
const row =
  "relative flex cursor-default items-center gap-1.5 rounded-md py-1 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground not-data-[variant=destructive]:focus:[&_.text-muted-foreground]:text-accent-foreground data-disabled:pointer-events-none data-disabled:opacity-50 data-blocked:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4";

export const menuItemClass = `${row} px-1.5 data-inset:ps-7 data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 data-[variant=destructive]:focus:text-destructive data-[variant=destructive]:*:[svg]:text-destructive dark:data-[variant=destructive]:focus:bg-destructive/20`;

/** Checkbox and radio rows put their check at the inline end, like every other menu. */
export const menuToggleItemClass = `${row} ps-1.5 pe-8 data-inset:ps-7`;

export const menuToggleIndicatorClass =
  "pointer-events-none absolute end-2 flex items-center justify-center";

export const menuSubTriggerClass = `${row} px-1.5 data-inset:ps-7 data-open:bg-accent data-open:text-accent-foreground`;

export const menuShortcutClass = "ms-auto ps-4 text-xs tracking-widest text-muted-foreground";

export const menuLabelClass =
  "px-1.5 py-1 text-xs font-medium text-muted-foreground data-inset:ps-7";

export const menuGroupHeadingClass = menuLabelClass;

export const menuSeparatorClass = "-mx-1 my-1 h-px bg-border";

/** Submenus open after a short pause so a diagonal sweep does not flash them. */
export const SUBMENU_OPEN_DELAY_MS = 100;

/**
 * A disabled row with a reason stays focusable and announced as unavailable, so
 * pointer, keyboard and screen-reader users all meet the reason. A disabled
 * row's `title` is treated as its reason when no `reason` is passed.
 */
export function menuItemReason(
  disabled: boolean | null | undefined,
  reason: string | null | undefined,
  title: string | null | undefined,
): string {
  if (!disabled) return "";
  return (reason ?? title ?? "").trim();
}

/** The document's reading direction; menus portal to the body, so they follow it. */
export function documentDirection(): "ltr" | "rtl" {
  return typeof document !== "undefined" && document.documentElement.dir === "rtl" ? "rtl" : "ltr";
}

/** Submenus open toward the inline end and flip when that side has no room. */
export function submenuSide(): "left" | "right" {
  return documentDirection() === "rtl" ? "left" : "right";
}
