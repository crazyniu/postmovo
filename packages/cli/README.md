# postmovo

Run the PostMovo CLI and MCP proxy without installing Go or downloading release archives by hand. The `postmovo` and `postmovo-mcp` commands resolve a verified prebuilt binary from the PostMovo GitHub release and exec it with your arguments.

```bash
npm install -g postmovo
postmovo --help
postmovo auth login
postmovo post create --help
```

`postmovo-mcp` exposes the same release's MCP proxy for agents and coding tools.

## How resolution works

1. `POSTMOVO_CLI_BIN` (or `POSTMOVO_MCP_BIN` for the proxy) points at an exact binary. Nothing is downloaded.
2. Otherwise the wrapper downloads `postmovo-<os>-<arch>` from a version-shaped GitHub release tag into `~/.cache/postmovo/cli/<tag>/` (override the root with `POSTMOVO_CLI_DIR`; the tag segment always applies), verifies its detached `.sha256` checksum, installs it atomically, and records the verified hash beside it.
3. Every later run re-verifies the cached binary against the recorded hash before executing it. A tampered, replaced, or symlinked cache forces a fresh verified download instead of running.
4. The child process inherits stdio, so interactive login, prompts, and TTY output behave like the native binary. Its exit code passes through unchanged.

Supported targets match the release matrix: `linux-x64`, `linux-arm64`, `darwin-arm64`, `darwin-x64`, `win32-x64`.

## Environment

| Variable                        | Effect                                                                    |
| ------------------------------- | ------------------------------------------------------------------------- |
| `POSTMOVO_CLI_TAG`              | GitHub release tag to install (default: pinned in `package.json`)         |
| `POSTMOVO_CLI_DIR`              | Binary cache directory                                                    |
| `POSTMOVO_CLI_BIN`              | Exact `postmovo` binary path, skips download                              |
| `POSTMOVO_MCP_BIN`              | Exact `postmovo-mcp` binary path, skips download                          |
| `POSTMOVO_CLI_ALLOW_UNVERIFIED` | `1` installs from releases that predate checksum assets (not recommended) |

Checksum verification fails closed: a mismatch or a missing `.sha256` asset aborts the install with a clear error. Releases that predate checksum assets need `POSTMOVO_CLI_ALLOW_UNVERIFIED=1` or, better, a newer release tag. The bypass prints a loud warning to stderr every time it is used, so check CI logs for it.

## Versioning

The npm package and the binaries share one version. `postmovo.releaseTag` in `package.json` names the release it downloads; `postmovo version` reports the installed binary's version.

## License

MIT. See [LICENSE](./LICENSE).
