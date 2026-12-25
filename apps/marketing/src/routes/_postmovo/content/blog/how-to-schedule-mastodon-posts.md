Mastodon servers can hold a post and publish it later, but the official website and apps have no button for it. You schedule a post through another app on the same account, such as Phanpy or Elk in the browser and Tusky on Android, or through a scheduler. PostMovo is a scheduler: it adds a queue with fixed posting times and sends the same news to your other networks, free for the first {{trial}} days.

## App or scheduler: which one you need

| Your situation                                                     | Use                           |
| ------------------------------------------------------------------ | ----------------------------- |
| Mastodon is your only network, a few posts a week                  | Phanpy, Elk or Tusky          |
| You want a queue with fixed times instead of a date for every post | A scheduler                   |
| The same news goes to Bluesky, Telegram or YouTube                 | A scheduler                   |
| You want to correct the text of a waiting post                     | A scheduler                   |
| You want to read your timeline and answer people                   | A Mastodon app, in every case |

## Schedule a post with a Mastodon app

Mastodon's interface for apps has a field called `scheduled_at`. An app sends the post with a date, and [the time must be at least five minutes in the future](https://docs.joinmastodon.org/methods/statuses/). The server keeps the post, so your phone and computer can be off.

Only the button is missing. Mastodon 5.0 brought [a new composer in December 2026](https://github.com/mastodon/mastodon/releases/tag/v5.0.0) without scheduling, and the [request for a scheduling page](https://github.com/mastodon/mastodon/issues/10088) was still open on December 23, 2026. These apps have it, most of them from [the list at fedi.tips](https://fedi.tips/scheduling-posts-on-mastodon/):

| Where           | App                                     | Good to know                                                                                |
| --------------- | --------------------------------------- | ------------------------------------------------------------------------------------------- |
| Browser         | [Phanpy](https://phanpy.social)         | Has a page with all scheduled posts                                                         |
| Browser         | [Elk](https://elk.zone)                 | Scheduling [came in December 2025](https://github.com/elk-zone/elk/pull/3476)               |
| Android         | Tusky, Fedilab, Moshidon, Subway Tooter | Tusky is free and well known                                                                |
| iPhone and iPad | Mona                                    | Scheduling is [a paid Pro feature](https://apps.apple.com/us/app/mona-classic/id1659154653) |
| Linux, Windows  | Tuba                                    | Desktop app                                                                                 |

Phanpy runs in any browser, so it is the quickest to try:

1. Open phanpy.social and sign in with your server's address.
2. Start a new post and write it.
3. Choose the clock icon, **Schedule post**.
4. Pick the date and time, [between 6 minutes and 90 days ahead](https://github.com/cheeaun/phanpy/blob/main/src/components/ScheduledAtField.jsx).
5. The send button now says **Schedule**. Press it.

Your waiting posts are on the Scheduled Posts page. You can move or delete them there. You cannot change the text: Mastodon lets an app [change the time of a scheduled post](https://docs.joinmastodon.org/methods/scheduled_statuses/) and nothing else. To fix a typo, delete the post and write it again.

## Queue a week of Mastodon posts in PostMovo

[Mastodon](/channels/mastodon) is open on every plan, for an account on any server.

1. Open **Connections**, choose **New connection**, then **Connect** beside Mastodon, and enter your server. You sign in on your own server's page, so PostMovo never sees your password.
2. Open **Posts → Queues** and choose **Configure** in the channel's row. Set the posting times and the time zone your followers live in.
3. Choose **Create post** and write the post. Add up to four pictures and select **ALT** on each to describe it.
4. In the Mastodon row, set the visibility, the content warning and the language. **Add poll** under the text adds a poll.
5. Choose **Queue** under **When to post**. The post takes the next free posting time. For an exact minute, choose **Schedule**.
6. Repeat with the next post, then look at the week in the calendar and drag what stands in the wrong place.

The post waits in PostMovo and not on your server, so you can still change its text, pictures and time. After it went out, it reads **Published** and links to the live post, and replies arrive in the [Inbox](/features/community).

[Connect your Mastodon account for free](https://app.postmovo.com/register)

[Plans](/pricing) start at {{essentials}} a month for five channels, with no limit on scheduled posts or threads. The weak point: PostMovo has no timeline to read, so you still need a Mastodon app for conversations.

## Limits of a scheduled post

A normal server allows this, according to [the official posting guide](https://docs.joinmastodon.org/user/posting/):

| What     | Default limit                                  |
| -------- | ---------------------------------------------- |
| Text     | 500 characters                                 |
| Links    | Always count as 23 characters                  |
| Mentions | Only the user name counts, not the server name |
| Pictures | 4 per post, 16 MB each                         |
| Video    | 1 per post, up to 99 MB                        |
| Poll     | 4 choices                                      |

Whoever runs a server can set another text limit, and some allow much more, so trust the counter in the composer.

If the server holds your posts, as with Phanpy, [Mastodon's own code](https://github.com/mastodon/mastodon/blob/main/app/models/scheduled_status.rb) adds three rules: at most 300 waiting posts, at most 25 for the same day, and at least five minutes ahead. Those posts also stay behind [when you move to another server](https://fedi.tips/scheduling-posts-on-mastodon/).

## Content warnings and alt text

Two habits are stronger on Mastodon than elsewhere, and a scheduled post should follow them too.

- **Content warnings.** A short line stands above the post, and the text stays folded until the reader opens it. People use it for heavy topics, spoilers and politics. The warning [counts toward the character limit](https://github.com/mastodon/mastodon/blob/main/app/validators/status_length_validator.rb), so a 40-character warning leaves 460 for the text.
- **Alt text.** Describe every picture in one or two plain sentences: "Three loaves of rye bread on a wooden table, the left one cut open." On Mastodon people ask for it when it is missing.

Write hashtags with capitals (#RyeBread), so that screen readers can say the words. Hashtags are also one of the main ways strangers find a post. [How many to use](/blog/how-many-hashtags-to-use) differs from network to network.

## A week you can copy

Say you run a small bookshop. The Scheduled column goes into the queue on Sunday. The Live column is ten minutes on the day.

| Day       | Scheduled                              | Live                          |
| --------- | -------------------------------------- | ----------------------------- |
| Monday    | A photo of new arrivals, with alt text | Answer replies in the evening |
| Wednesday | A question about favorite first lines  | Join two conversations        |
| Friday    | Saturday's reading, with time and link | Boost a local author's post   |

Do not skip the Live column. Mastodon shows people the accounts they follow and the posts those accounts boost. An account that only sends gives nobody a reason to boost it.

If the bookshop is on Bluesky as well, choose both channels in the same post. In the Bluesky row, turn on **Write a different text** and shorten the text to 300 characters. [Scheduling on Bluesky](/blog/how-to-schedule-bluesky-posts) covers the rest.

> **Tip:** When bad news breaks, open **Connections**, choose **⋯** beside the channel and **Pause queue**. A cheerful scheduled post looks cold on the wrong day.

## Frequently asked questions

### Can I schedule posts in the official Mastodon app?

No. The official website and apps have no scheduling button, even in version 5.0. The server supports it, so other apps such as Phanpy, Elk and Tusky can do it with the same account.

### Where can I see my scheduled Mastodon posts?

In an app that can schedule, for example on the Scheduled Posts page in Phanpy. The posts are stored on your server, so another app with this function can show them too. Posts planned in PostMovo are listed under **Posts**, also in the **Calendar** view.

### How far ahead can I schedule a Mastodon post?

The server's minimum is five minutes, and we found no maximum in the code. Single apps set their own: Phanpy stops at 90 days.

### Can I edit a scheduled Mastodon post?

If your server holds it, you can change only the time. In a scheduler such as PostMovo you can change everything until it goes out.

### Is there a free way to schedule Mastodon posts?

Yes. Phanpy, Elk and Tusky are free. PostMovo is free for the first {{trial}} days.
