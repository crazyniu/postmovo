You want your app, script or release pipeline to post to social media. Doing that against each network directly means one developer app, one review process, one token flow and one set of media rules per network. A social media API puts one interface in front of all of them. This walkthrough uses the PostMovo REST API to create a post for several channels with one request, schedule it, and read what happened, with every call shown as `curl`.

## What a social media API takes off your hands

- One sign-in model. You send one bearer token. The connections to each network are made once in PostMovo, in the browser, and you never handle their tokens.
- One shape for a post. The same JSON creates a post for one channel or five. Each channel gets its own version of it.
- One place for results. You ask one endpoint whether each channel published, and get the link or the error.
- Checks before publishing. The API can validate a post against each channel's limits before anything is sent.

You still decide what to say and when. The API is the delivery part.

> **Tip:** PostMovo publishes to YouTube, Discord, Bluesky, Mastodon and [more networks](/channels) today. The other networks open as each one approves the PostMovo app, and the API can only post to channels you have connected. The requests below stay the same when more networks open.

## Before you start

You need a PostMovo account with at least one connected channel, and an API key. The API is part of every plan, the Free plan included.

1. In PostMovo, open Settings, then API, and choose New key.
2. Name the key after the thing that will use it, such as "release script".
3. Choose the access level. "REST API read-only" can list and read. "REST API read and change" can also create, edit, schedule and publish posts.
4. Copy the key. It is shown once.

Keep the key out of your source code. Put it in an environment variable or your platform's secret store:

```sh
export POSTMOVO_TOKEN="paste-your-key-here"
```

Every request goes to one base URL and carries the key as a bearer token:

```text
https://app.postmovo.com/api/v1
```

## Step 1: find your workspace and channel IDs

A workspace holds your channels and posts. List the workspaces the key can see:

```sh
curl https://app.postmovo.com/api/v1/workspaces \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Accept: application/json"
```

Take an `id` from the response, then list that workspace's connected accounts:

```sh
curl "https://app.postmovo.com/api/v1/accounts?workspace_id=ws_..." \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Accept: application/json"
```

Each account has an `id` and a `platform`. Those IDs are what you post to. An account with `needs_reconnect` set to true has to be reconnected in PostMovo before it can publish.

## Step 2: create the post with one request

The API calls a post a publication. One `POST /publications` creates it for every account you list:

```sh
curl https://app.postmovo.com/api/v1/publications \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: release-4-2-announcement" \
  --data '{
    "workspace_id": "ws_...",
    "title": "Release 4.2",
    "content_profile": "short_text",
    "source_text": "Version 4.2 is out. Imports are faster and exports now include tags.",
    "social_account_ids": ["acc_discord", "acc_telegram"],
    "scheduled_at": "2027-01-12T09:00:00Z"
  }'
```

What the fields mean:

- `workspace_id`, `title`, `content_profile` and `source_text` are required. The title is internal and is not published.
- `content_profile` says what kind of post this is. It is one of `short_text`, `thread`, `link_share`, `image_post`, `carousel`, `story`, `short_video` or `long_video`.
- `social_account_ids` lists the accounts to post to. Leave it out and you get a draft with no destinations.
- `scheduled_at` is an RFC 3339 time. Leave it out to create a plain draft.
- The `Idempotency-Key` header makes a retry safe. More on that below.

The response is the saved post, with its `id`, its `status` and a `revision` number. Keep the `id` and the `revision`.

Creating a post does not publish it, even with a time set. That is on purpose: you get a chance to check it first.

## Step 3: validate it

Ask PostMovo whether every channel will accept the post:

```sh
curl https://app.postmovo.com/api/v1/publications/pub_.../validate \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Content-Type: application/json" \
  --data '{}'
```

The answer has `valid`, true or false, and a list of `issues`. Each issue has a `code` and a `message`, for example text that is too long for one network. Fix what it reports before you go on.

## Step 4: schedule it

Scheduling confirms the time you saved. Send the `revision` from your latest response as `expected_revision`. The `1` below stands for that number:

```sh
curl https://app.postmovo.com/api/v1/publications/pub_.../schedule \
  -X POST \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: release-4-2-schedule" \
  --data '{"expected_revision": 1}'
```

The post is now on the calendar in PostMovo, where a person can still [move it or edit it](/features/publish).

Two variations use the same body:

- To publish immediately, call `POST /publications/{id}/publish-now`.
- To take a scheduled post back, call `POST /publications/{id}/cancel`.

If you would rather use a channel's own posting times than pick a time yourself, ask for the next free one with `GET /posting-schedules/next-slot?workspace_id=...&social_account_id=...` and use the `slot_time` it returns as `scheduled_at`.

## Step 5: read what happened

Schedule and publish responses include a `job_id`. For a post published now, poll the job until it is `completed` or `failed`:

```sh
curl https://app.postmovo.com/api/v1/jobs/job_... \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Accept: application/json"
```

For a scheduled post, do not wait on the job. It stays pending until the scheduled time.

After the post has gone out, read it:

```sh
curl https://app.postmovo.com/api/v1/publications/pub_... \
  -H "Authorization: Bearer $POSTMOVO_TOKEN" \
  -H "Accept: application/json"
```

The `renditions` array has one entry per channel, each with its own `status`, the `external_url` of the published post, and an `error_message` if that channel failed. One channel can fail while the others succeed, so check each one. `GET /publications/{id}/events` returns the ordered history when you need more detail.

## Retries without double posts

Networks time out. A naive retry posts twice. Two small habits prevent that.

- Send an `Idempotency-Key` on every write. If you repeat a request with the same key and the same body, PostMovo treats it as the same request. Build the key from something stable, such as your release number. The same key with a different body returns `409`.
- Send `expected_revision` on every change. If someone edited the post in the app after you read it, you get `409` instead of overwriting their work. Read the post again and decide.

A few status codes are worth handling by name:

- `401`: the key is missing, expired or revoked.
- `403`: the key's access level, workspace or plan does not allow this.
- `422`: the request or the post failed validation.
- `429`: too many requests. Wait for the number of seconds in the `Retry-After` header.

Every error body is a problem details object with `status`, `title`, `detail` and a stable `code`. Branch on `code`. Log the `X-Request-ID` response header so support can find the request.

## Get told instead of asking

Polling works, but a webhook is tidier. `POST /webhooks` with a `workspace_id`, an https `url` and a list of `events` registers an endpoint. Events include `post.published`, `post.failed` and `channel.disconnected`. The response returns a signing `secret` once. Each delivery carries `X-PostMovo-Signature` and `X-PostMovo-Timestamp` headers, so your endpoint can check that the call came from PostMovo.

## Other ways in

Raw HTTP works from any language. Depending on the job, one of these may be less work:

- A TypeScript SDK and a CLI wrap the same API. See [the developer docs](https://postmovo.com/docs/automate/api).
- [The n8n node](/blog/automate-social-media-with-n8n) suits a flow you would rather draw than code.
- [The MCP server](/mcp) lets an AI assistant such as Claude Code or Cursor do the same work from a sentence.

## A short checklist before you ship

1. The key is in a secret store and limited to one workspace.
2. Every write sends an `Idempotency-Key`.
3. Every change sends `expected_revision`.
4. You validate before you schedule.
5. You read each channel's result, and someone is told when one fails.
6. First runs create drafts only, and a person reads them.

## Frequently asked questions

### Is the PostMovo API free?

Yes. The API is part of every plan, including the Free plan, which covers up to three channels. Request limits depend on your plan, and a full window answers with `429` and a `Retry-After` header.

### Do I need a developer app on each social network?

No. You connect each channel once in PostMovo, in the browser, and the API posts through that connection. Your code only holds a PostMovo API key.

### Can one request post to several networks?

One `POST /publications` creates the post for every account in `social_account_ids`, and each channel gets its own version. A second short request, `/schedule` or `/publish-now`, sends it on its way.

### How do I upload an image or a video?

Media has its own three-request upload that returns a media ID you attach to the post. The steps are in [the media guide](https://postmovo.com/docs/automate/api/media).

### Where is the full reference?

The OpenAPI contract lists every path, field and header. Start from [the HTTP API guide](https://postmovo.com/docs/automate/api), which links to the reference and the contract.
