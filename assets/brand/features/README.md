# Feature icons

These transparent SVG icons are the artwork of the customer guides. Each pictogram fills a 24px grid, with a few transparent square cuts along one edge. The artwork is identical in light and dark themes, using deeper silhouettes and pale badge colors for details. Accounts uses linked chains, Find people uses a person and magnifier, and Workspaces uses a team.

Use icons beside visible feature names. App controls, navigation, provider marks, status glyphs, and the protected OpenPost Converge mark keep their own icon systems. Do not use these feature icons in authenticated app chrome.

| Feature    | Icon                                                     | Palette              |
| ---------- | -------------------------------------------------------- | -------------------- |
| Compose    | <img src="compose.svg" alt="" width="24" height="24">    | `#c96d32`, `#ffad66` |
| Calendar   | <img src="calendar.svg" alt="" width="24" height="24">   | `#477d62`, `#72d18d` |
| Analytics  | <img src="analytics.svg" alt="" width="24" height="24">  | `#477d62`, `#72d18d` |
| Media      | <img src="media.svg" alt="" width="24" height="24">      | `#397b86`, `#72d18d` |
| Inbox      | <img src="inbox.svg" alt="" width="24" height="24">      | `#a84b5b`, `#ffad66` |
| Accounts   | <img src="accounts.svg" alt="" width="24" height="24">   | `#4770a0`, `#9fc3e4` |
| Ideas      | <img src="ideas.svg" alt="" width="24" height="24">      | `#a97925`, `#ffd45c` |
| Workspaces | <img src="workspaces.svg" alt="" width="24" height="24"> | `#875d3e`, `#ffad66` |

The SVGs are hand-authored and remain sharp at small sizes. Distribute public artwork through `scripts/asset-surfaces.ts` and `bun scripts/sync-assets.mjs` when a consuming surface changes.
