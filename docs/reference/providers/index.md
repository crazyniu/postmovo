---
description: Compare provider setup, implemented formats, account requirements, limits, and common problems.
---

# Providers

OAuth and social app setup cause many connection errors. Use this guide as you turn on each network.

## Current social network connections

What each network needs before people can connect it.

| Network         | Sign-in method                | Server setup                                    | Status       | Notes                                                                                  |
| --------------- | ----------------------------- | ----------------------------------------------- | ------------ | -------------------------------------------------------------------------------------- |
| Bluesky         | App password                  | None                                            | Built-in     | Users connect with handle + app password.                                              |
| X               | OAuth 1.0a                    | Client ID + secret                              | Configurable | Requires an X developer app with OAuth 1.0a user auth enabled.                         |
| Mastodon        | OAuth 2.0 per instance        | Dynamic registration or `MASTODON_SERVERS` JSON | Configurable | One app per instance, unless dynamic registration is enabled.                          |
| LinkedIn        | OAuth 2.0                     | Client ID + secret                              | Configurable | Replies may need extra approval.                                                       |
| Threads         | Meta OAuth                    | Client ID + secret + redirect URI               | Configurable | Public media URL required.                                                             |
| Facebook        | Meta OAuth                    | Provider app registry                           | Configurable | Pages only; public HTTPS media required.                                               |
| Instagram       | Meta OAuth                    | Provider app registry                           | Configurable | Business or Creator account; public media URL required.                                |
| TikTok          | OAuth 2.0                     | Provider app registry                           | Configurable | Video and photo paths; provider approval and public media required.                    |
| YouTube         | Google OAuth                  | Provider app registry                           | Configurable | One-video upload with configurable privacy; live verification recommended.             |
| Pinterest       | OAuth 2.0                     | Standard-access provider app                    | Configurable | See [Pinterest](pinterest.md).                                                         |
| Google Business | Google OAuth                  | Google-approved provider app                    | Configurable | See [Google Business](googlebusiness.md).                                              |
| Telegram        | Instance-owned bot            | Bot token, username, and webhook secret         | Configurable | See [Telegram](telegram.md).                                                           |
| Discord         | OAuth bot or incoming webhook | Bot application for OAuth bot mode              | Built-in     | Users can connect a bot guild or webhook; text and streamed attachments are supported. |
| Slack           | OAuth 2.0                     | Client ID + secret                              | Configurable | One approval per Slack workspace; each channel is an account.                          |
| dev/null        | SSH private key               | None                                            | Built-in     | Users connect with username + private key; commits are signed on their GitHub account. |

Start with one network. Check that its callback works before you add another. A configured app may still need the network's approval and a valid account grant.

Working code and app keys do not prove that a real account can publish each post type. Publish a test post of each type before you rely on it.

Social app keys come from the deployment: older environment variables, or `OPENPOST_PROVIDER_APPS` JSON and its `_FILE` form.

Mastodon often needs this setup because each server can need its own app. People can still connect a public Mastodon server from Accounts when that server allows automatic app setup. For other OAuth networks, use these settings when you want to supply your own app keys.

OpenPost loads the effective registry at startup. Restart OpenPost after you change a provider app.

If connection or publishing fails, use [Provider Troubleshooting](troubleshooting.md) to collect diagnostics and map common OAuth, permission, media URL, and publishing errors to the right fix.

## Publishing through Zernio

You need a [Zernio account](https://zernio.com) to create a key.

The tables on this page describe direct connections. On Hosted and self-hosted instances, an instance admin can configure [one Zernio key](../configuration/environment-variables.md#zernio-publishing), a profile and allowed networks for a workspace they administer. Members with connection rights choose **Continue with Zernio** and authorize the destination in their browser. The OpenPost server verifies the sign-in with Zernio. The account keeps its network name and reports `publishing_backend: "zernio"`. Each destination uses the matching connection for delivery. OpenPost records success after Zernio confirms that destination.

- Facebook Pages, Threads, LinkedIn, X, Google Business and Discord support text or a single JPEG or PNG. Existing Bluesky and Telegram connections have the same limits. Use direct connections for new Bluesky and Telegram accounts.
- Instagram and Pinterest require one image. Pinterest also requires a board ID.
- YouTube and TikTok require one MP4 and an explicit audience or visibility choice.
- Slack supports channel text through Zernio or a direct bot connection.
- Existing Snapchat connections support Saved Story photos and Spotlight videos on eligible Public Profiles. Snap currently blocks new Zernio connections.
- WhatsApp Business cannot be connected. Accounts connected earlier stay listed and can be disconnected.

OpenPost uploads files directly. Analytics, comments and reviews are opt-in per account. See [Zernio setup and format limits](https://postmovo.com/docs/self-hosting/integrations/zernio).

## Support matrix

What the code can publish. The network's own review and the account type may allow less.

| Platform        | Text posts | Image posts | Threads / replies           | Scheduled posts | Video posts                                                     | Account versions | Analytics                                            |
| --------------- | ---------- | ----------- | --------------------------- | --------------- | --------------------------------------------------------------- | ---------------- | ---------------------------------------------------- |
| X               | Yes        | Yes         | Yes                         | Yes             | Yes; account tier and API limits set the rules                  | Yes              | Account and post numbers                             |
| Mastodon        | Yes        | Yes         | Yes                         | Yes             | Yes; the server sets its limits                                 | Yes              | Account and post numbers                             |
| Bluesky         | Yes        | Yes         | Yes                         | Yes             | One MP4 up to 100 MB                                            | Yes              | Account and post numbers                             |
| LinkedIn        | Yes        | Yes         | Child posts become comments | Yes             | One MP4 from 3 seconds to 30 minutes, up to 500 MiB             | Yes              | Profiles and Organization Pages with approved access |
| Threads         | Yes        | Yes         | Yes                         | Yes             | One video or a mixed carousel; public media links are required  | Yes              | Requires insights permission                         |
| Facebook        | Yes        | Yes         | Page comment replies        | Yes             | Public video links, Stories, Reels, and long videos             | Yes              | Page and post numbers                                |
| Instagram       | No         | Yes         | Comment replies             | Yes             | Reels, Stories, and carousels; public media links are required  | Yes              | Requires insights permission                         |
| TikTok          | No         | Yes         | No                          | Yes             | One video or 1–35 photos; app review may be required            | Yes              | Requires stats and video-list permissions            |
| YouTube         | No         | No          | Comment replies             | Yes             | One Short or video with title, description, and privacy options | Yes              | Channel and video numbers                            |
| Pinterest       | Gated      | Gated       | No                          | Gated           | Gated; no public Hosted claim                                   | Gated            | Gated; no public Hosted claim                        |
| Google Business | Gated      | Gated       | No                          | Gated           | Gated; no public Hosted claim                                   | Gated            | Location analytics gated. No per-post insights.      |
| Telegram        | Gated      | Gated       | No                          | Gated           | Gated; no public Hosted claim                                   | Gated            | Gated; no public Hosted claim                        |
| Discord         | Yes        | Yes         | Reply links between parts   | Yes             | Yes, within the webhook's file-size limit                       | Yes              | No analytics                                         |
| dev/null        | Yes        | Yes         | Replies                     | Yes             | No                                                              | Yes              | No                                                   |

Comments and replies and Analytics are optional and per connected account. Each feature starts off for a newly connected account. Enable supported features after connection or in Account details. Disabling a feature stops future provider reads and writes without deleting stored history or revoking provider authorization. Availability depends on provider support, required scopes, and plan access as distinct facts. Existing accounts keep their current behavior after upgrade. Use each provider page to see which optional features that provider supports.

Comments and replies are available for X, Mastodon, Bluesky, LinkedIn, Threads, Facebook Pages, Instagram, and YouTube. Analytics is available for X, Mastodon, Bluesky, LinkedIn, Threads, Facebook, Instagram, TikTok, and YouTube. Google Business location metrics require separate analytics approval. Discord webhooks support neither; Discord bot analytics is available only where the connected bot account exposes it.

## Implementation limits

Use this table when checking implemented formats and safe provider limits. Limits were reviewed against official provider documentation on 2026-08-03. Connected-account or instance limits override these safe defaults where OpenPost can resolve them.

| Provider         | Text implementation                                   | Image implementation                              | Video implementation                                                                                                 | Threading implementation                                 | Scheduling  | Variants    |
| ---------------- | ----------------------------------------------------- | ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- | ----------- | ----------- |
| X                | 280 standard or 25,000 subscribed weighted characters | Up to 4 images                                    | One video; 20 minutes/8 GiB standard or 125 minutes/16 GiB subscribed; real-account verification still required      | Replies                                                  | Implemented | Implemented |
| Mastodon         | Implemented                                           | Up to 4 attachments                               | MP4, MOV, or WebM under a safe 99 MiB default; connected instances can advertise their actual formats and size limit | Replies                                                  | Implemented | Implemented |
| Bluesky          | Implemented                                           | Up to 4 images                                    | One MP4 video via `app.bsky.video.*`; real-account verification still required                                       | AT Protocol reply refs                                   | Implemented | Implemented |
| LinkedIn         | Implemented                                           | One JPG/PNG/GIF image, 2-20 images, or a document | One MP4, 3 seconds to 30 minutes and up to 500 MiB; live-account verification is still recommended                   | Thread children are posted as comments                   | Implemented | Implemented |
| Threads          | Implemented                                           | One image or a 2-20 item carousel                 | One video or mixed carousel with public HTTPS media                                                                  | `reply_to_id`                                            | Implemented | Implemented |
| Facebook         | Implemented                                           | One image or a 2-10 image multi-photo post        | One public HTTPS video URL; Story publishing accepts exactly one image or video                                      | Comment replies                                          | Implemented | Implemented |
| Instagram        | No text-only path                                     | Single image and carousel paths                   | Reels for Business and Creator accounts; live-account verification is still recommended                              | Comment replies and Story paths for implemented settings | Implemented | Implemented |
| TikTok           | No text-only path                                     | 1-35 JPEG/WebP photos, up to 20 MB each           | One MP4 or MOV up to 10 minutes and 4 GB through Direct Post or inbox/upload; app review still applies               | No threading path                                        | Implemented | Implemented |
| YouTube          | No text-only path                                     | Thumbnail only                                    | Short and Video uploads with privacy, category, title, description, and resumable upload                             | Comment replies and moderation                           | Implemented | Implemented |
| Pinterest        | Implemented                                           | One to five images                                | One resumable MP4 video                                                                                              | No threading path                                        | Implemented | Implemented |
| Google Business  | 1500 characters                                       | One JPEG/PNG photo by public URL                  | No video path; photo only                                                                                            | No threading path                                        | Implemented | Implemented |
| Telegram bot     | Implemented                                           | Photos, documents, and media groups               | Video and media groups                                                                                               | Visible ordered caption-overflow follow-up               | Implemented | Implemented |
| Discord Webhooks | Implemented                                           | Up to 10 file attachments                         | MP4, MOV, or WebM; OpenPost uses Discord's safe 10 MiB default because the actual limit can vary                     | Reply references between segments                        | Implemented | Implemented |
| dev/null         | 3-4,000 characters                                    | Up to 3 JPEG/PNG/WebP images, 10 MB each          | No video path                                                                                                        | Replies                                                  | Implemented | Implemented |

## Known limitations

- **Video support is uneven:** implementation exists across multiple providers, but support is still provider-dependent and some paths need end-to-end verification with real accounts.
- **TikTok and YouTube have provider gates:** TikTok Direct Post requires app audit approval, while unaudited Google projects can force YouTube uploads to private. Verify each production account and format before relying on either integration.
- **OpenPost hides actions an account cannot use:** the app explains when an account, permission, review, partner, or platform search requirement blocks a control.
- **X limits are resolved per account:** Basic, Premium, and Premium+ accounts use subscribed text and video limits when X verifies the tier. Unknown or stale tiers use standard limits.
- **Social APIs can change:** platforms may change their APIs, limits, or app review rules at any time.
- **OAuth tokens require HTTPS:** callbacks need a valid domain with TLS for OAuth to work.

A platform can offer a feature while OpenPost still marks its implementation missing or untested. "Implemented" means the code path exists in OpenPost. "Verified" means the implementation has been confirmed against a live provider account recently. Deployment details still matter. Threads, Facebook, Instagram, and TikTok direct-post flows depend on public media URLs, and LinkedIn depends heavily on granted app permissions.

## Notes for each network

- **X:** Requires an X developer app with OAuth 1.0a user auth enabled and matching callback URLs.
- **Mastodon:** Setup is per instance. Custom public instances can be entered from Accounts; operator-pinned instances can use `MASTODON_SERVERS` or `OPENPOST_PROVIDER_APPS`.
- **Bluesky:** Uses handle plus app password. No server-side OAuth app is required.
- **LinkedIn:** Permissions and app review can block some posts or replies even when OpenPost supports them.
- **Threads:** Media must be reachable at a public `OPENPOST_MEDIA_URL`, and Meta fetches those files server-side.
- **Facebook:** Use provider key `facebook`. OpenPost connects a selected Page and supports text, one image or video, photo posts with 2–10 images, Stories, and Page comment replies. Media must use public HTTPS links.
- **Instagram:** Use provider key `instagram`. Direct login connects a Business or Creator account through Instagram or a linked Facebook Page. It supports one image, carousels, Stories, Reels, and comment replies. Account access and live tests still apply.
- **TikTok:** Use provider key `tiktok`. OpenPost supports direct and inbox video uploads plus photo posts through public HTTPS media links. App review and live tests still apply.
- **YouTube:** Use provider key `youtube`. OpenPost connects a selected channel, uploads one video with privacy, title, description, thumbnail, and playlist settings, and supports comment replies and moderation. Test a live channel before you rely on it.
- **Pinterest:** Needs Standard access for real Pins. See [Pinterest](pinterest.md).
- **Google Business:** Use provider key `googlebusiness`. OpenPost connects a selected location and supports STANDARD, EVENT, and OFFER local posts with durable reconciliation. It needs Google's approval of the APIs. See [Google Business](googlebusiness.md).
- **Telegram:** One bot for the whole instance. See [Telegram](telegram.md).
- **Discord:** Connect an incoming webhook URL or an instance-configured OAuth bot. OpenPost streams attachments and uses a safe 10 MiB file limit because Discord's actual limit can vary by server and account.
- **WordPress, DEV, Hashnode, Nostr and listmonk:** No operator setup. Customers paste their own credential: a WordPress application password, a DEV API key, a Hashnode access token (writing needs a blog on Hashnode Pro), a Nostr private key or a listmonk API token. DEV, Hashnode and listmonk take text only, because PostMovo's media links expire.
- **Tumblr, Twitch, Kick and Dribbble:** Register an OAuth application with the network and use provider keys `tumblr`, `twitch`, `kick` and `dribbble` with redirect URI `/api/v1/accounts/<provider>/callback`. Twitch and Kick send messages to the connected account's own chat. Dribbble needs an account that may upload shots. Live tests still apply.
- **Slack:** Create a Slack app with the bot scopes `chat:write`, `chat:write.public`, `channels:read`, `groups:read` and `files:write`, and redirect URI `/api/v1/accounts/slack/callback`. Use provider key `slack`. Activate public distribution before other Slack workspaces connect. Keep token rotation off; PostMovo does not refresh Slack tokens.
- **Whop:** No operator setup. Customers paste an API key of their own Whop business with the permissions `company:basic:read`, `forum:read` and `forum:post:create`. Whop's API has no way to delete a post.
- **dev/null:** Connect with a username and a dedicated SSH private key whose public half is on your GitHub account. New accounts need approval before commits are public, and dev/null allows 10 commits a minute. See the [dev/null boundary](devnull.md).

Social network API rules, access, request limits, and app review can change. Check that network's docs if a feature stops working.

See [Analytics](https://postmovo.com/docs/guides/quickstart) for collection timing, metric definitions, reconnect requirements, and provider-specific coverage. See [Accounts](https://postmovo.com/docs/guides/quickstart) and [Engagement, Inbox, and Notifications](https://postmovo.com/docs/guides/quickstart) for the per-account optional feature model.
