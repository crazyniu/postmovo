# Testing

CI is the full run. Locally, run what your change touches.

```bash
bun run check:affected                          # what the uncommitted files need
bun run check:affected --base origin/dev/postmovo-brand
bun run test -- backend ./internal/queue -run TestWorker
cd apps/web && bunx vitest run --project server src/lib/errors.test.ts
bun test scripts/tasks.test.mjs
bun run test -- e2e site.spec.ts                # the public site in a browser
```

`check:affected --plan` prints what would run and what it leaves out. A change to shared configuration runs the full local gate, `bun run preflight`.

## Go

Tests run on PostgreSQL 17. `bun run test -- backend` starts a private server; for a direct `go test`, export its address first:

```bash
export OPENPOST_TEST_POSTGRES_URL="$(bun scripts/test-postgres.mjs url)"
```

Each test clones a template database through `testdb.New(t)`. Stop the server with `bun scripts/test-postgres.mjs stop`.

## Web

- `*.test.ts` files run in Node, in CI and locally.
- `*.svelte.test.ts` files mount a component in Chromium with `bun run --cwd apps/web test:browser`. CI only checks their types, so run the ones you touch.

## Browser

- `tests/marketing` and `tests/docs` open the public site; CI runs them before a site deployment.
- `tests/image` opens the main pages of the built server image, English and Chinese, before an app deployment.

For a visible change, look at the page yourself: light and dark, desktop and phone width, keyboard, long texts, browser console.
