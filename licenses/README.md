# Third-Party Notices

Dependency licenses remain available through their upstream packages and lockfiles.

PostMovo is based on [OpenPost](https://github.com/getopenpost/openpost) under the AGPL-3.0-only license; see `LICENSE`.

The text card renderer bundles the fonts in `apps/server/internal/textcards/fonts/`:

- Noto Sans CJK (a subset of the bold weight), Noto Sans Arabic, Noto Sans Hebrew, Noto Color Emoji and Titillium Web are under the SIL Open Font License 1.1. Keep the `OFL*.txt` notices with them.
- Noto Sans Bold is Copyright 2012 Google Inc., under the Apache License 2.0.

Interface icons come from Lucide under the ISC License, with portions derived from Feather under the MIT License. The interface components are adapted from shadcn-svelte under the MIT License; see `packages/ui/NOTICE.md`.

The web app loads libheif, with libde265, to open HEIC photos. Both are under the LGPL-3.0; `libheif-js` ships them unchanged as a file of its own, with its license in the package.
