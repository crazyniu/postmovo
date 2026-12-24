A social media API lets your own code post to several networks through one interface: one key, one JSON format, one place to read the result. With the PostMovo API, one request creates a post for all your channels and a second one schedules it. The API is part of the Free plan, and every call below is ready to copy as `curl`.

## One API, or one per network

|                         | Directly with each network              | Through a social media API                              |
| ----------------------- | --------------------------------------- | ------------------------------------------------------- |
| Accounts for developers | An app, and often a review, per network | One API key                                             |
| Sign-in                 | A token flow per network, with refresh  | Channels are connected once in the browser              |
| A post                  | A different format for each             | The same JSON, with an own text per channel if you want |
| Limits                  | You keep track of them                  | A `validate` request checks them                        |
| Result                  | Each network's own errors               | One status, link or error per channel                   |

Go direct if you need one network only and features no scheduler covers. Take a shared API if the same message goes to several places.

PostMovo publishes to [27 networks](/channels), from Instagram, LinkedIn and TikTok to Discord, Telegram, WordPress and DEV. YouTube is the one exception for a program: a request prepares the draft, and a person approves every upload in PostMovo.

## Get a key and send the first request

1. Sign up for PostMovo and connect a channel with **+** beside **Channels**.
2. Open **Settings › API** and choose **New key**. Name it after the program that will use it.
3. Choose the access level **REST API read and change**, limit the key to **This workspace only** and pick an expiration.
4. Copy the key. It is shown once. Put it into your secret store, never into the source code.

```sh
export POSTMOVO_TOKEN="op_cli_..."
export POSTMOVO_BASE="https://api.postmovo.com/v1"

curl "$POSTMOVO_BASE/workspaces" \
  -H "Authorization: Bearer $POSTMOVO_TOKEN"
```

Take the `id` of your workspace and list its channels:

```sh
curl "$POSTMOVO_BASE/accounts?workspace_id=ws_..." \
  -H "Authorization: Bearer $POSTMOVO_TOKEN"
```

Each entry has an `id` and a `platform`. These IDs do not change, so store them. An entry with `needs_reconnect: true` cannot publish until someone reconnects it in the app.

{{status:instagram,linkedin,tiktok}}

[Get your API key for free](https://app.postmovo.com/register)

## Create the post for all channels

The API calls a post a publication. One request creates it for every account you list:

```sh
curl "$POSTMOVO_BASE/publications" \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: release-4-2-create" \
  --data '{
    "workspace_id": "ws_...",
    "title": "Release 4.2",
    "content_profile": "short_text",
    "source_text": "Version 4.2 is out. Exports now include tags.",
    "social_account_ids": ["acc_discord", "acc_telegram"],
    "scheduled_at": "2027-01-12T09:00:00Z"
  }'
```

- `title` is an internal name and is not published.
- `content_profile` is `short_text`, `thread`, `link_share`, `image_post`, `carousel`, `story`, `short_video` or `long_video`.
- `scheduled_at` is a time with an offset. Leave it out for a plain draft.

The answer holds the `id` and a `revision` number. Nothing goes out yet, even with a time set. That is on purpose: the post is now a draft you or a colleague can open in the app.

## Validate, then schedule

```sh
curl "$POSTMOVO_BASE/publications/pub_.../validate" \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN"
```

You get `valid` and a list of `issues`, such as a text that is too long for one channel. When it is valid, confirm the time. `expected_revision` is the number from your latest answer:

```sh
curl "$POSTMOVO_BASE/publications/pub_.../schedule" \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: release-4-2-schedule" \
  --data '{"expected_revision": 1}'
```

The post stands on [the calendar](/features/publish), where a person can still move or edit it. Three relatives of this request:

| You want                                     | Request                                                                         |
| -------------------------------------------- | ------------------------------------------------------------------------------- |
| Publish at once                              | `POST /publications/{id}/publish-now`                                           |
| Give each channel its next free posting time | `POST /publications/{id}/queue`, with a key at the level **CLI and automation** |
| Take it back                                 | `POST /publications/{id}/cancel`                                                |

For a different text on each channel, send `PUT /publications/{id}/renditions` before you schedule. [Images and videos](https://postmovo.com/docs/automate/api/media) take three requests and give you a media ID to attach.

## Read what happened

Publishing runs in the background. After the time has passed, read the post:

```sh
curl "$POSTMOVO_BASE/publications/pub_..." \
  -H "Authorization: Bearer $POSTMOVO_TOKEN"
```

`renditions` has one entry per channel with its `status`, the `external_url` of the live post, or an `error_message`. One channel can fail while the others succeed, so check each. `POST /publications/{id}/retry-failed` repeats only the failed ones.

To be told instead of asking, open **Settings › Webhooks**, choose **Add endpoint** and pick events such as `post.published` and `post.failed`. Each call is signed.

## Never post twice

A request times out, your script repeats it, and the announcement appears twice. Two habits prevent that:

- **Send an `Idempotency-Key`** with every write, built from something stable such as the release number. The same key with the same body returns the first result and does nothing again.
- **Send `expected_revision`** with every change. If someone edited the post in the app, you get `409` and their work is safe. Read the post again, then decide.

| Status           | What to do                                                              |
| ---------------- | ----------------------------------------------------------------------- |
| `401`, `403`     | Check the key, its access level and its workspace                       |
| `402`            | A plan limit is reached, such as 10 scheduled posts per channel on Free |
| `409`            | Read the post again and send the current revision                       |
| `422`            | Fix the fields named in the answer                                      |
| `429`            | Wait for the seconds in `Retry-After`                                   |
| `5xx` on a write | Repeat with the same `Idempotency-Key`                                  |

## Limits per plan

| Plan       | Keys | Requests in 15 minutes | Requests in 24 hours |
| ---------- | ---- | ---------------------- | -------------------- |
| Free       | 1    | 150                    | 600                  |
| Essentials | 3    | 450                    | 1,800                |
| Team       | 5    | 1,500                  | 6,000                |

There is a 30-day limit too, which grows with your channels: 1,000 requests per channel on Free. One post needs about four requests, so a release script never comes near it. A loop over an old archive does. [Prices](/pricing) are per channel.

## When curl is not the right tool

- **TypeScript:** [the SDK](https://postmovo.com/docs/automate/sdk) wraps the same requests with types.
- **Shell and CI:** the `postmovo` command creates and schedules in one line.
- **A flow you draw:** [the n8n node](/blog/automate-social-media-with-n8n).
- **A sentence instead of code:** [an AI assistant over MCP](/blog/post-from-the-terminal-with-claude-code).

## Frequently asked questions

### Is there a free social media API?

Yes. PostMovo's Free plan includes one API key for three channels and 10 scheduled posts per channel.

### Do I need a developer app on each network?

No. You connect each channel once in PostMovo, and your code holds only a PostMovo key.

### Can I post on behalf of my own users?

Yes. Register an app client and send your users through a consent page, as in [the guide for apps](https://postmovo.com/docs/automate/apps). An API key is for your own workspaces.

### Can one request post to several networks?

One request creates the post for every account in `social_account_ids`. A second short one schedules or publishes it.

### Can I upload YouTube videos with it?

You can prepare them. Upload the file, attach the media ID, and set title, description and privacy for the YouTube channel; `short_video` makes a Short. Then a person opens the draft in PostMovo and schedules or publishes it, because YouTube's rules ask for a person's approval of every upload. [The docs](https://postmovo.com/docs/automate/data-model#youtube-needs-your-approval) say what a program gets and what it does not.
