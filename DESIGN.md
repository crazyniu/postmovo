# Design

The app is built on shadcn-svelte, style `nova`: its components, neutral colours and Geist, with the brand purple as `--primary`. People choose light, dark or system, nothing else. The values are the `:root` and `.dark` blocks of `packages/ui/src/lib/tokens.css`, in the format shadcn themes use: to change the theme, replace those two blocks. This page says how to use the parts.

## Principles

1. Each screen answers one question. Lead with the answer.
2. One filled accent action per screen. Everything else is outline or ghost.
3. Say things once. Remove a sentence that repeats the title, a label or the state.
4. Show a notice only when the reader can act on it. Never hide a warning, a limit or a failure to look calm.
5. A disabled control says why. An empty state offers the next action.
6. Unmeasured is not zero: show `-`.
7. Prefer doing it with an undo over asking first. Confirm only what cannot be undone, and name the consequence.

## Look

- **Colour**: purple `#612BD3` (`#A57BFF` on dark) marks the next action, focus, links and selection. Red is for destructive actions and errors, green for confirmed success. `--chart-1` to `--chart-5` are data colours; grey is for "other".
- **Type**: Geist. 14px for controls and text, 12px the smallest. Sentence case, no spaced capitals. Monospace only for IDs, tokens and code.
- **Shape**: corners come from `--radius`. Separate with space and one thin line. Shadows only on menus and dialogs.
- **Motion**: 160 to 240ms, ease-out, none when the reader asks for reduced motion. Nothing moves while idle, and a hovered box never shifts.
- **Touch**: targets of 44px on touch screens, visible focus everywhere, no text below 4.5:1 contrast.

## Building blocks

What the framework has, comes from the framework (`packages/ui/src/lib/components`): buttons, fields, selects, tables, cards, dialogs, sheets, menus, tabs, toggles, tooltips, toasts, alerts, badges, progress, pagination, charts. Our own shared parts in `apps/web/src/lib/components` and `apps/web/src/lib/postmovo/kit` are made of these. A colour, size or shadow is never written into a page. To take a newer component, copy it from the shadcn-svelte registry and keep the additions its file comments name.

- **Page**: `PageContainer` with a title equal to the menu entry. Page actions and filters stay in place while content loads.
- **Tabs**: underlined `Tabs`, or `PageTabs` when each tab is a page. A segmented switch only for two or three views of the same data.
- **Filters**: one row with search and one filter popover.
- **Rows**: one line, title first, state as a quiet badge, details in muted text.
- **Feedback**: errors at their cause (`InlineNotice`), success as a toast, `EmptyState` with one title, one line and one action, `PageLoading` shaped like the content.
- **Forms**: `Field` with the shared inputs, never native ones.
- **Charts**: `AreaChart`, `BarChart` and `DotChart` from `@openpost/ui/components/charts`.
- **Menus**: leading icons for all items or none. An object's "…" and right-click open the same list. One single action is a button, not a menu.
- **Tooltips** are rare: for a cut-off name, an avatar without a name, a full date, or why a control is disabled. Never on common icons or on anything with a visible label. A plain `title` is enough: `TitleTips` in the root layout shows every title as the shared tooltip. Use `Tip` for a name with a hint or a shortcut.
- **Networks**: `platform-tile.svelte` and `network-mark.svelte` draw the marks. Do not alter official logos.

## Words

- Short, familiar, active. No idioms, no hype, no filler.
- Say channel, post, queue, approval, workspace. Never Rendition, Social Set, client review.
- A button names its action; an error says what happened and what to do.

## Public site

`postmovo.com` has its own dark design. Its tokens (`--pm-*`), type and components are in `apps/marketing/src/routes/_postmovo/`. Violet marks the next action. Product pictures are live components with sample data. Never invent numbers, ratings or quotes. The docs use Fumadocs with neutral surfaces.

## Before you finish

Look at the result in light and dark, at desktop, 390px and 320px, with the keyboard, and with long names. Check the browser console. Read every sentence once more in place.
