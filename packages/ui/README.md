# OpenPost UI

Shared Svelte 5 controls, the look, local icons and styles for OpenPost and standalone tools. The package has no SvelteKit, API, auth, telemetry or generated-translation dependency.

```svelte
<script lang="ts">
  import { Button, Input, Textarea } from '@openpost/ui';
</script>
<Button>Generate</Button>
```

Import `@openpost/ui/style.css` after Tailwind CSS 4. The stylesheet registers the packaged components as Tailwind sources. Consumers bundle the fonts: Geist and Geist Mono. Import `@openpost/ui/tokens.css` alone for React or other CSS consumers that need the palette without Svelte controls.

Use the `components/<name>` exports for compound controls, such as `@openpost/ui/components/dialog`. Shared controls accept standard Svelte snippets and native event props.

## Look

The components are shadcn-svelte's, style `nova`. `src/lib/tokens.css` holds the theme as shadcn themes write it, a `:root` and a `.dark` block; replace these two to change the look everywhere, then run `bun scripts/sync-static-ui.mjs` in the repository root. The page sets the `dark` class for the dark scheme. `page-parts.css` lays out the app's own parts and takes every colour from the theme. `ThemeIcon` draws the icon set by role.

UI labels default to English. Svelte consumers call `provideUiMessages` from `messages` during root initialization to adapt labels to their localization system. Context keeps labels local to each component tree; no app-generated modules or global locale state belong in this package.

## Build and consume

Run `devenv shell -- bunx turbo run check --filter @openpost/ui` from the repository root. Package builds emit JavaScript, Svelte components and declarations into `dist`. The build lock protects shared output when root checks launch multiple Turbo processes.

OpenPost uses workspace dependencies. Separate repositories may install versioned registry releases or `npm pack` archives of `packages/ui`. Archives contain the compiled library and licenses, with no sibling-checkout paths. Rebuild, repack and update the consumer lockfile together when the library changes.

Licensed under AGPL-3.0-only, matching OpenPost. Third-party dependencies retain their own licenses.
