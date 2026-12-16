# PostMovo Fork Conventions

PostMovo is a fork of [OpenPost](https://github.com/getopenpost/openpost), licensed AGPL-3.0-only. This page covers what is different about working in the fork. Everything else in `AGENTS.md` and the other developer docs still applies; where they disagree, this page wins.

## Base

- Upstream: OpenPost v9.16.0, commit `2a7826346741fa3a758ea70364e4bb29f88a0802`, imported in `786ad27`.
- Update this line in the same pull request as every upstream sync.

## Repositories

- `crazyniu/postmovo` is public. It is both the open-source project and where development happens: code, issues and pull requests live here.
- Internal documents (the PRD, assessments, platform application records) live in a separate private repository. Locally, clone it into `docs/postmovo/`; that folder is ignored by Git, and the `repository-policy` check fails if anything under it is committed.

## Language

- Everything in this repository is in English: code, comments, commit messages, pull request titles and descriptions, issues, docs, changelog fragments, and product copy in the default locale.
- Translations in the app's locale files are the only exception.

## Scope

- Product scope comes from the internal PRD. Where it differs from `PRODUCT.md`, the PRD wins.
- `PRODUCT.md` and `DESIGN.md` stay as upstream wrote them until PostMovo replaces them, so upstream syncs stay simple.

## Branches and pull requests

- The trunk is `dev/postmovo-brand`, the default branch. Every change lands there through a pull request; the branch ruleset blocks direct pushes and force pushes.
- Work on a short-lived branch named `<type>/<short-slug>`, for example `feat/connect-sessions` or `fix/tiktok-privacy-default`.
- Squash-merge into the trunk and delete the branch. The pull request title becomes the commit title, so it follows the commit rules below.
- A pull request merges when `repository-policy` passes. Read the `CI` results too: do not add new failures.
- `main` is the production line. It does not exist yet. Create it, and merge into it, only with the owner's confirmation. Pushes to `main` run the full CI gates.
- Upstream's rule to commit straight to `main` does not apply here.

## Commits

- Use [Conventional Commits](https://www.conventionalcommits.org/) as upstream does: `feat:`, `fix:`, `docs:`, `ci:`, `chore:`, `refactor:`, `test:`. Release versions are derived from them.
- Put the issue number in the title when the change resolves an issue, for example `feat: connect sessions for API clients (#12)`.
- A `feat` or `fix` change adds a `changes/<name>.md` fragment or carries a `Changelog: none` trailer (see `changes/README.md`).
- Author commits with a GitHub noreply address. Commit metadata is public.

## Keep the fork mergeable

Upstream ships often. Every line we change can conflict on the next sync.

- Prefer configuration, feature flags and environment variables to editing upstream code. Switch off features PostMovo does not sell; do not delete them.
- Do not rename internal identifiers: Go module and package paths, the `openpost` binary, `OPENPOST_*` environment variables, database objects, and `@openpost/*` packages. Rebrand only what users see.
- Put PostMovo-only code in new files whose names make that clear, rather than spreading edits through upstream files.
- Add each deliberate change to upstream behavior to [Fork divergences](#fork-divergences) in the same pull request.

## Sync with upstream

1. Fetch the upstream release tag.
2. Merge it on a branch named `sync/openpost-vX.Y.Z`. Do not rebase the trunk.
3. Resolve conflicts, keeping the divergences listed below.
4. Open a pull request titled `chore: sync OpenPost vX.Y.Z` that also updates [Base](#base).

## License obligations

Users of a hosted AGPL program must be able to get the source of the version they use.

- Deploy only commits that are in this repository.
- Point the source links in the app, the website, the plan catalog and the container image at this repository. Today they still point to upstream.
- Keep `LICENSE`, `licenses/` and the other third-party notices intact, and credit OpenPost as the upstream project.

## CI

- `repository-policy` runs on every pull request and on pushes to the trunk and `main`. It is fast and is the check the ruleset requires.
- `CI` runs on pull requests to the trunk and to `main`, and on pushes to `main`. A pull request runs only the gates for the surfaces it touches.
- There is no nightly run: upstream's nightly run qualifies release candidates, and nothing is released from the trunk yet.
- Upstream's maintenance workflows are disabled in the repository settings: README assets, product screenshot refresh, and the Expo SDK refresh. Re-enable one with `gh workflow enable <file>` only if PostMovo takes over that job.
- `release.yml` still deploys to upstream's hosting. Do not run it until it is replaced with PostMovo's deployment.
- Dependabot opens weekly update pull requests. Merge security fixes; routine updates arrive with upstream syncs.

## Secrets

- This repository is public. Never commit credentials, provider app secrets, tokens, dotenv files or production data.
- Provider app credentials go in environment variables, the file named by `OPENPOST_PROVIDER_APPS_FILE`, or the instance admin screen.

## Deployment

- Deploy to production only with the owner's confirmation.

## Fork divergences

- Domains: `openpo.st` is replaced with `postmovo.com` and `app.postmovo.com` in server configuration, legal policy constants, CORS defaults, docs and the plan catalog. Some references remain.
- Marketing site: the PostMovo name in the header, the privacy notice and data-deletion section, and the terms contact address.
- `.github/workflows/ci.yml`: also runs on pull requests to `dev/postmovo-brand`; no nightly schedule.
- `.github/workflows/repository-policy.yml`: the check the ruleset requires.
- `.gitignore`: ignores `/docs/postmovo/` for the local checkout of the internal documents.
- `AGENTS.md`: the PostMovo fork section and the routing row for the internal documents.
