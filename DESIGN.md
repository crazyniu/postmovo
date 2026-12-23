# Design

One calm look for everyone: flat surfaces, cool neutrals, Inter, and the brand purple as the only accent. People choose light, dark or system, nothing else. Values live in `packages/ui/src/lib/themes/look/colors.ts`; this page says how to use them.

## Principles

1. Each screen answers one question. Lead with the answer.
2. One filled accent action per screen. Everything else is outline or ghost.
3. Say things once. Remove a sentence that repeats the title, a label or the state.
4. Show a notice only when the reader can act on it. Never hide a warning, a limit or a failure to look calm.
5. A disabled control says why. An empty state offers the next action.
6. Unmeasured is not zero: show `-`.
7. Prefer doing it with an undo over asking first. Confirm only what cannot be undone, and name the consequence.

## Look

- **Colour**: purple `#612BD3` (`#A57BFF` on dark) marks the next action, focus, links and selection. Red is for destructive actions and errors, green for confirmed success. `chart1` to `chart5` are data colours; grey is for "other".
- **Type**: Inter. 14px for controls and text, 13px the smallest. Page titles 20px. Sentence case, no spaced capitals. Monospace only for IDs, tokens and code.
- **Shape**: corners 6, 8 and 10px. Separate with space and one thin line; no card inside a card. Shadows only on menus and dialogs.
- **Motion**: 160 to 240ms, ease-out, none when the reader asks for reduced motion. Nothing moves while idle, and a hovered box never shifts.
- **Texture**: none, except the dither pattern inside charts.
- **Touch**: targets of 44px on touch screens, visible focus everywhere, no text below 4.5:1 contrast.

## Building blocks

Use the shared ones in `packages/ui` and `apps/web/src/lib/components` before making anything new.

- **Page**: `PageContainer` with a title equal to the menu entry. Page actions and filters stay in place while content loads.
- **Tabs**: underlined `Tabs`, or `PageTabs` when each tab is a page. A segmented switch only for two or three views of the same data.
- **Filters**: one row with search and one filter popover.
- **Rows**: one line, title first, state as a quiet badge, details in muted text.
- **Feedback**: errors at their cause (`InlineNotice`), success as a toast, `EmptyState` with one title, one line and one action, `PageLoading` shaped like the content.
- **Forms**: shared inputs only, never native ones.
- **Menus**: leading icons for all items or none. An object's "…" and right-click open the same list. One single action is a button, not a menu.
- **Tooltips** are rare: for a cut-off name, an avatar without a name, a full date, or why a control is disabled. Never on common icons or on anything with a visible label. Use `Tip`, not `title`.
- **Networks**: `platform-tile.svelte` and `network-mark.svelte` draw the marks. Do not alter official logos.

## Words

- Short, familiar, active. No idioms, no hype, no filler.
- Say channel, post, queue, approval, workspace. Never Rendition, Social Set, client review.
- A button names its action; an error says what happened and what to do.

## Public site

`postmovo.com` has its own dark design. Its tokens (`--pm-*`), type and components are in `apps/marketing/src/routes/_postmovo/`. Violet marks the next action. Product pictures are live components with sample data. Never invent numbers, ratings or quotes. The docs use Fumadocs with neutral surfaces.

## Before you finish

Look at the result in light and dark, at desktop, 390px and 320px, with the keyboard, and with long names. Check the browser console. Read every sentence once more in place.
