export type ThemeScheme = "light" | "dark";

export const THEME_ICON_ROLES = [
  "add",
  "analytics",
  "appearance",
  "archive",
  "arrow-down",
  "arrow-left",
  "arrow-right",
  "arrow-up",
  "at",
  "audio",
  "billing",
  "calendar",
  "camera",
  "camera-switch",
  "check",
  "chevron-down",
  "chevron-left",
  "chevron-right",
  "chevron-up",
  "close",
  "compose",
  "communications",
  "controls",
  "copy",
  "code",
  "delete",
  "download",
  "drag",
  "edit",
  "editors",
  "external-link",
  "eye",
  "eye-off",
  "filter",
  "feedback",
  "favorite",
  "file",
  "growth",
  "github",
  "help",
  "history",
  "home",
  "image",
  "image-add",
  "idea",
  "language",
  "media",
  "link",
  "lock",
  "lock-open",
  "logout",
  "mail",
  "menu",
  "more-horizontal",
  "more-vertical",
  "notification",
  "organization",
  "poll",
  "publications",
  "redo",
  "refresh",
  "remove",
  "save",
  "search",
  "security",
  "send",
  "settings",
  "share",
  "sparkles",
  "sort",
  "tag",
  "time",
  "unlink",
  "upload",
  "user",
  "users",
  "video",
  "workspace",
  "undo",
  "assistant",
  "launch",
  "key",
  "devices",
  "storage",
  "folder",
  "inbox",
  "layout",
  "swap",
  "repeat",
  "plugin",
  "reply",
] as const;
export type ThemeIconRole = (typeof THEME_ICON_ROLES)[number];

const THEME_ACTION_INTENTS = [
  "focal",
  "primary",
  "ordinary",
  "quiet",
  "destructive",
  "link",
] as const;
export type ThemeActionIntent = (typeof THEME_ACTION_INTENTS)[number];

export const THEME_COLOR_TOKEN_KEYS = [
  "canvas",
  "ink",
  "surface",
  "surfaceRaised",
  "surfaceSunken",
  "mutedInk",
  "border",
  "input",
  "focus",
  "selection",
  "selectionInk",
  "caret",
  "link",
  "brand",
  "brandInk",
  "workspace",
  "workspaceInk",
  "overlay",
  "scrim",
  "danger",
  "dangerInk",
  "success",
  "successInk",
  "warning",
  "warningInk",
  "info",
  "infoInk",
  "actionFocal",
  "actionFocalInk",
  "actionFocalHover",
  "actionFocalActive",
  "actionPrimary",
  "actionPrimaryInk",
  "actionPrimaryHover",
  "actionPrimaryActive",
  "actionOrdinary",
  "actionOrdinaryInk",
  "actionOrdinaryBorder",
  "actionOrdinaryHover",
  "actionOrdinaryActive",
  "actionQuiet",
  "actionQuietInk",
  "actionQuietHover",
  "actionQuietActive",
  "actionDestructive",
  "actionDestructiveInk",
  "actionDestructiveHover",
  "actionDestructiveActive",
  "actionLink",
  "actionLinkHover",
  "disabled",
  "disabledInk",
  "field",
  "fieldInk",
  "fieldBorder",
  "fieldHover",
  "fieldFocus",
  "fieldDisabled",
  "fieldDisabledInk",
  "cardHover",
  "navigationHover",
  "navigationActive",
  "navigationActiveInk",
  "sidebar",
  "sidebarInk",
  "sidebarActive",
  "sidebarActiveInk",
  "sidebarBorder",
  "chrome",
  "chromeInk",
  "browserSurface",
  "browserChrome",
  "chart1",
  "chart2",
  "chart3",
  "chart4",
  "chart5",
] as const;
export type ThemeColorToken = (typeof THEME_COLOR_TOKEN_KEYS)[number];
export type ThemeColorTokens = Record<ThemeColorToken, string>;

export const THEME_PROTECTED_EDITOR_TOKEN_KEYS = [
  "editorCanvas",
  "editorPanel",
  "editorControl",
  "editorControlHover",
  "editorBorder",
  "editorMuted",
  "editorText",
  "editorFocus",
  "editorFocusBorder",
  "timelineTrack",
  "timelineClip",
  "timelineWaveform",
  "timelinePlayhead",
  "timelineSelection",
  "canvasPasteboard",
  "canvasGrid",
  "canvasHandle",
  "canvasSelection",
  "canvasSafeArea",
  "protectedGlyph",
] as const;
export type ThemeProtectedEditorToken = (typeof THEME_PROTECTED_EDITOR_TOKEN_KEYS)[number];
export type ThemeProtectedEditorTokens = Record<ThemeProtectedEditorToken, string>;

export const THEME_TYPOGRAPHY_ROLE_KEYS = [
  "display",
  "title",
  "body",
  "label",
  "metadata",
  "code",
] as const;
export type ThemeTypographyRole = (typeof THEME_TYPOGRAPHY_ROLE_KEYS)[number];

export interface ThemeTypographyRoleTokens {
  family: string;
  fallbacks: string[];
  weight: number;
  size: string;
  lineHeight: string;
  tracking: string;
}

export interface ThemeTypographyTokens {
  display: ThemeTypographyRoleTokens;
  title: ThemeTypographyRoleTokens;
  body: ThemeTypographyRoleTokens;
  label: ThemeTypographyRoleTokens;
  metadata: ThemeTypographyRoleTokens;
  code: ThemeTypographyRoleTokens;
}

export interface ThemeSpacingTokens {
  base: string;
  controlHeight: string;
  compactControlHeight: string;
  touchTarget: string;
  pageGutter: string;
  sectionGap: string;
  componentGap: string;
}

export interface ThemeCornerTokens {
  radius: string;
  radiusSm: string;
  radiusMd: string;
  radiusLg: string;
  radiusMedia: string;
  radiusPill: string;
  borderWidth: string;
  borderStyle: "solid" | "dashed";
}

export interface ThemeElevationTokens {
  card: string;
  popover: string;
  dialog: string;
  focalAction: string;
}

export const THEME_MOTION_RECIPE_KEYS = [
  "press",
  "hover",
  "selection",
  "entry",
  "exit",
  "loading",
  "pageTransition",
] as const;
export type ThemeMotionRecipeName = (typeof THEME_MOTION_RECIPE_KEYS)[number];

export interface ThemeMotionTokens {
  press: ThemeMotionRecipe;
  hover: ThemeMotionRecipe;
  selection: ThemeMotionRecipe;
  entry: ThemeMotionRecipe;
  exit: ThemeMotionRecipe;
  loading: ThemeMotionRecipe;
  pageTransition: ThemeMotionRecipe;
}

export interface ThemeMotionRecipe {
  duration: string;
  easing: string;
  distance: string;
  opacity: number;
}

export interface ThemeShellTokens {
  contentMaxWidth: string;
  sidebarWidth: string;
  headerHeight: string;
  mobileNavigationHeight: string;
}

/** The sizes of what every page is put together from: toolbar, table, drawer and panel. */
export interface ThemePartsTokens {
  /** Between the controls of a toolbar, and between a panel's rows. */
  controlGap: string;
  panelPadding: string;
  tableHeadHeight: string;
  tableRowHeight: string;
  /** The narrowest a card of a card grid gets. */
  cardWidth: string;
  /** An hour of the calendar's week. */
  hourHeight: string;
  /** Details and short forms. */
  drawerWidth: string;
  /** A post with its networks. */
  drawerWideWidth: string;
  /** A form with its preview beside it. */
  drawerFullWidth: string;
  /** The column the sections of Settings stand in. */
  settingsWidth: string;
}

export interface ThemeSchemeManifest {
  colors: ThemeColorTokens;
  protectedEditor: ThemeProtectedEditorTokens;
  typography: ThemeTypographyTokens;
  spacing: ThemeSpacingTokens;
  shape: ThemeCornerTokens;
  elevation: ThemeElevationTokens;
  motion: ThemeMotionTokens;
  shell: ThemeShellTokens;
  parts: ThemePartsTokens;
}
