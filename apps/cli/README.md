# PostMovo CLI

Command-line client for a running PostMovo instance.

## Build

From the repository root:

```sh
devenv shell -- bash -lc 'cd apps/cli && go build ./cmd/postmovo'
```

The binary is written to `apps/cli/postmovo`.

## Install

During development, install into your Go bin directory:

```sh
devenv shell -- bash -lc 'cd apps/cli && go install ./cmd/postmovo'
devenv shell -- bash -lc 'cd apps/cli && go install ./cmd/postmovo-mcp'
```

Add `$(go env GOPATH)/bin` to your `PATH` if it is not already there.

## Quickstart

Add an instance profile:

```sh
postmovo instance add local http://localhost:8080
postmovo instance use local
postmovo instance health
```

Hosted profiles are not rewritten automatically. To move a profile that points
exactly to the former Hosted address, replace that named profile explicitly:

```sh
postmovo instance add hosted https://app.postmovo.com
postmovo instance use hosted
postmovo auth login https://app.postmovo.com
```

Use your existing profile name in place of `hosted`. Self-hosted profiles are
unchanged.

Log in with the browser device flow:

```sh
postmovo auth login http://localhost:8080
```

For headless shells, print the verification URL and code without opening a browser:

```sh
postmovo auth login http://localhost:8080 --device
```

For automation, pass an existing API token through stdin:

```sh
printf '%s\n' "$POSTMOVO_TOKEN" | postmovo auth login http://localhost:8080 --with-token
```

Select a workspace:

```sh
postmovo workspace list
postmovo workspace use personal
```

## Account and media commands

List, rename, and disconnect connected social accounts:

```sh
postmovo account list
postmovo account list --platform x
postmovo account rename x --slug main-x
postmovo account disconnect <account-id> --yes
```

`account connect` prints a one-time link where the owner of a new channel signs
in at the network; provider credentials stay on the server. Add `--wait` to wait
for the result. Running it again for the same channel reconnects it.

See what a network accepts, and look up its boards, playlists or channels:

```sh
postmovo account settings x
postmovo account options youtube youtube_playlists --search launch
postmovo account create-option pinterest pinterest_boards "Winter recipes"
```

Pin a published post, see who follows a channel, and run a Discord server's
events and roles:

```sh
postmovo post pin <post-id> bluesky
postmovo analytics audience instagram
postmovo discord events community
```

List commands return one page; `--all` reads every page. Send any other request
of the API with `postmovo api`:

```sh
postmovo api list webhook
postmovo api GET /publications -q workspace_id={workspace_id} --all
```

Upload and list workspace media:

```sh
postmovo media upload ./image.png --alt "Product screenshot"
postmovo media list --limit 25
```

`postmovo post view <id>` includes destination-specific variants. Replace source
attachments with repeatable or comma-separated `--media` values on `post update`,
or use `--media ''` to clear them.

## Account targeting

Use `account list` to see account IDs, slugs, and platform selectors. Pass
`--accounts` when a post or thread should have destinations. If
`--accounts` is omitted, the item is created as a draft with no destinations.

## Posting

Create a draft:

```sh
postmovo post create --content "Hello from PostMovo" --accounts x --workspace personal
postmovo post create --content "Draft without destinations yet"
```

Schedule a post with natural language or RFC3339:

```sh
postmovo post create --content "Launch note" --accounts x,linkedin --schedule "tomorrow 2pm"
postmovo post create --content "Launch note" --accounts x --schedule 2026-06-20T14:00:00Z
```

Use the next available posting slot from the workspace schedule:

```sh
postmovo post create --content "Launch note" --accounts x --schedule next-slot
postmovo thread create ./thread.md --accounts x,linkedin --schedule next-slot
```

List and inspect posts:

```sh
postmovo post list --status scheduled --limit 20
postmovo post view <post-id>
```

Create a thread from markdown segments separated by `---` lines:

```sh
postmovo thread create ./thread.md --accounts x --schedule "next monday 9am"
```

## Rich posts

Use `post create` with `--content-profile` for platform-specific post types and media workflows:

```sh
postmovo post create --content-profile link_share --accounts linkedin --url https://postmovo.com --content "Launch notes"
postmovo post create --content-profile short_video --accounts youtube,tiktok --video-title "Short title" --video-description "YouTube description" --caption "TikTok caption" --media ./short.mp4
postmovo post create --content-profile long_video --accounts youtube --video-title "Full walkthrough" --video-description "Long-form description" --privacy private --media ./walkthrough.mp4 --schedule next-slot
postmovo post schedule post_123 --at "tomorrow 9am"
```

YouTube asks for your approval of every upload: a video you schedule or publish from here goes out once you approve it in PostMovo.

Continue the same post lifecycle without dropping to raw HTTP:

```sh
postmovo post update post_123 --title "Final launch" --schedule "Friday 10am"
postmovo post variants post_123 --file ./variants.json
postmovo post reply variant_123 --body "Follow-up" --at "tomorrow 9am"
postmovo post comments variant_123
postmovo post reply-comment '<opaque-comment-id>' --body "Thanks!"
postmovo post hide-comment '<opaque-comment-id>'
postmovo post delete-comment '<opaque-comment-id>' --confirm
```

## Diagnostics

```sh
postmovo auth status
postmovo doctor
postmovo instance diagnostics --deployment docker-compose --provider youtube --logs-file ./postmovo.log --json
postmovo auth token list
postmovo completion bash
postmovo --version
```

## MCP stdio proxy

`postmovo-mcp` lets desktop MCP clients talk to the same authenticated remote
`/mcp` endpoint using the active CLI profile and token. Configure an instance
and log in with `postmovo` first, then point the MCP client at:

```sh
curl -fsSL https://raw.githubusercontent.com/getpostmovo/postmovo/main/scripts/install-cli.sh | sh -s -- --with-mcp
postmovo auth login https://your-postmovo-host.example
postmovo-mcp --profile local
```

You can also pass `--instance` and `--token` directly for automation.

The proxy writes standard newline-delimited MCP JSON on stdout, accepts the same
format on stdin, and keeps legacy `Content-Length` framing for older desktop
clients. It also forwards the protocol version negotiated during initialization
to the remote Streamable HTTP endpoint.
