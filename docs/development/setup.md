# Set up a checkout

Install Git and the Bun version in `package.json`. The full app also needs Node.js 24, Go and PostgreSQL 17 with its server tools on your PATH; [Devenv](https://devenv.sh) provides them all.

```bash
git clone https://github.com/crazyniu/postmovo.git
cd postmovo
bun dev
```

Open the address printed after `OpenPost ready`. The first run installs dependencies and starts a private PostgreSQL. Every checkout has its own address, ports, database and keys under `.devenv/state/app/`. Press Ctrl+C to stop.

- `bun run setup` prepares tests: translations, SvelteKit types and Chromium.
- `bun run doctor` shows which tools were found.
- To use your own database, keys or storage, run `bun dev backend` and `bun dev frontend` in two terminals. The API reads `apps/server/.env`; [the example](../../apps/server/.env.example) lists the variables.

## Only the web app, the site or the docs

These need Git, Bun and Node.js, no Go and no database:

```bash
bun run setup frontend   # or marketing, docs
bun dev frontend
```

The web app alone needs a running API: set `OPENPOST_DEV_BACKEND_URL`. `bun run setup docs --plan` prints the steps without running them.

## Commands

`format`, `lint`, `check`, `test` and `build` take one scope after `--`: `frontend`, `backend`, `cli`, `marketing` or `docs`. Without a scope they run everything. Unchanged work comes from the Turbo cache in `.turbo/cache`.

Object storage tests need the hosted profile: `devenv up --profile hosted -d postgres rustfs`, then `devenv --profile hosted shell -- bash scripts/test-hosted-data-plane.sh`.
