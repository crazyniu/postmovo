# postmovo: rules for coding agents

Installs the `postmovo` CLI and the `postmovo-mcp` proxy. The npm package downloads the matching release binary and verifies its SHA-256 checksum. The npm commands are Node wrappers around that binary, so they need Node 20+ whenever they run. A release binary installed directly does not need Node.

## Install and auth

```sh
npm install -g postmovo
postmovo auth login              # browser
postmovo auth login --device     # headless
printf '%s\n' "$POSTMOVO_TOKEN" | postmovo auth login --with-token
postmovo workspace list && postmovo workspace use <name-or-id>
postmovo account list
```

- The CLI talks to https://app.postmovo.com. Credentials go in the OS keyring.
- Unattended: set `POSTMOVO_WORKSPACE` (workspace ID), `POSTMOVO_TOKEN`, and optionally `POSTMOVO_PROFILE`. Flags `--profile`, `--instance`, `--workspace`, `--token` override per command.
- Use a token limited to one workspace, with an expiry. Never echo it or pass `--token` in a logged command.
- Connect social accounts in the web app. The CLI never collects network credentials.
- `postmovo doctor` checks local setup; `postmovo instance health` checks the instance.

## Draft, schedule, publish

Creating never publishes.

```sh
postmovo post create --content "Text" --accounts x,linkedin   # IDs, slugs, or platform names
postmovo post create --content-profile image_post --accounts linkedin \
  --content "Text" --media ./cover.png --media-alt "Alt text"
postmovo thread create ./thread.md --accounts x               # parts split by a --- line
postmovo post validate <post-id> --json
postmovo post schedule <post-id> --at "Friday 10am"
postmovo post publish-now <post-id>
```

- `--schedule` on a create command saves the draft, then schedules it. If scheduling fails, the error names the saved post: run `post schedule <post-id>` on it, not `post create` again.
- Check `postmovo provider readiness --json` and `provider capabilities --provider <key> --json` before using a new network.

## Inspect and recover

```sh
postmovo post view <post-id> --json
postmovo post events <post-id> --json
postmovo jobs list --json
postmovo post retry <post-id> <account-id>
```

- `scheduled`, `publishing`, and a queued job are not final. Check each account's variant.
- Retry the failed account only. Publishing the post again can post twice to accounts that succeeded.

## Scripts

- `--json` gives machine-readable output in the API response shape. Table and prose output may change.
- Store the post ID in job output and check it before a rerun creates anything.
- Use RFC 3339 times or `--yes`, or a natural-language time waits for confirmation. `--file -` reads post text from stdin.
- `--yes` skips prompts. `post delete-variant` and `post delete-comment` need `--confirm`.
- The wrapper passes the binary's exit code through unchanged. The docs do not define specific exit codes.

## MCP proxy

`postmovo-mcp` runs the same release's MCP proxy for agents and coding tools. See https://postmovo.com/docs/mcp/index.md (HTML: https://postmovo.com/docs/mcp).

## Read more

- Every command and flag: `postmovo <command> --help`
- Index for agents: https://postmovo.com/docs/llms.txt
- Markdown pages (append `.md`):
  - https://postmovo.com/docs/automate/cli/index.md
  - https://postmovo.com/docs/automate/cli/publishing.md
  - https://postmovo.com/docs/automate/cli/inspect-and-recover.md
  - https://postmovo.com/docs/automate/cli/scripts-and-ci.md
  - https://postmovo.com/docs/automate/cli/reference.md
