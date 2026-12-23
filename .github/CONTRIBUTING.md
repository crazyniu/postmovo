# Contributing to PostMovo

[Set up a checkout](../docs/development/setup.md) with `bun dev`, and read [how this repository works](../docs/development/postmovo-fork.md).

Before you open a pull request against `dev/postmovo-brand`:

- Run `bun run check:affected`. [Testing](../docs/development/testing.md) explains the other checks.
- Give the pull request a [Conventional Commits](https://www.conventionalcommits.org/) title, such as `fix: keep a paused queue on hold`.
- Say what users notice, what you checked and what you did not.
- Add screenshots for a visible change.
- Use the shared form controls and follow [DESIGN.md](../DESIGN.md).
- Never commit credentials, tokens, dotenv files or production data.

[AGENTS.md](../AGENTS.md) has the technical rules; they apply to people and coding agents alike. Report vulnerabilities through the [security policy](SECURITY.md).
