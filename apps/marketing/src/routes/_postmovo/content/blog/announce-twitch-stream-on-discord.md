To announce a Twitch stream on Discord automatically, add a bot such as Streamcord or Sapphire to your server, choose your Twitch channel, and pick the Discord channel for the alerts. The bot posts a link each time you go live. It reaches only people who are free at that minute, so send a second message earlier in the day. Discord cannot schedule one, and a scheduler such as PostMovo does it for free.

## The two messages, and who sends them

| Message                                | When                             | Best sender                                |
| -------------------------------------- | -------------------------------- | ------------------------------------------ |
| "Live now" with the link               | The moment you start             | A bot, because it notices when you go live |
| What happens tonight, and at what time | The day before or in the morning | A scheduler, prepared for the whole week   |
| The best clip and the next date        | The day after                    | A scheduler, or you                        |

None of the three appears on Discord by itself.

## "Live now": set up a bot

| Bot                                                             | Price                             | Good to know                                          |
| --------------------------------------------------------------- | --------------------------------- | ----------------------------------------------------- |
| [Streamcord](https://streamcord.io)                             | Free, Pro from $2.99 a month      | Twitch, YouTube and Kick, can filter by game or title |
| [Sapphire](https://sapph.xyz)                                   | Free                              | Updates the message while you are live                |
| [MEE6](https://mee6.xyz/en/plugins/twitch)                      | Twitch alerts are part of Premium | Custom text, can ping a role                          |
| [Moobot](https://moo.bot/docs/using-your-twitch-bot-on-discord) | Part of the Moobot chat bot       | Links the recording after the stream                  |

1. Open the bot's website and choose Add to Discord. You need the right to manage the server.
2. Read the permissions it asks for. An alert bot needs to see and write in one channel. It does not need to be an administrator.
3. In the bot's dashboard, choose Twitch alerts and enter your Twitch name.
4. Pick the channel, for example #live, and write the message.
5. Make a role called Live that people can pick themselves, and let the bot ping that role. If you ping @everyone four times a week, people mute the server.
6. Go live for two minutes as a test. Check the link on a phone.

IFTTT has [a ready-made rule](https://ifttt.com/applets/qhCgst6R-announce-twitch-streams-to-discord-for-streamers) for this too, but its free plan [looks for new events about once an hour](https://ifttt.com/plans). An alert that arrives when the stream is half over is of little use.

## The messages before the stream: schedule a week at once

The announcements are the same work every week, so write them together on Sunday. In [PostMovo](/channels/discord):

1. In Discord, open your announcement channel and choose **Edit Channel**, then **Integrations**, then **Webhooks**. Create a webhook and copy its URL.
2. In PostMovo, choose **+** beside **Channels**, pick Discord and paste the URL. Connect Bluesky or Mastodon the same way, if you are there.
3. Choose **New** and write the message for the first stream day. Use one of the templates below.
4. Tick **Create another**, so that the composer stays open for the next message.
5. Open the menu beside **Add to Queue**, choose **Custom time**, and set the morning of that day. Repeat for the other days.
6. Look at the week in the calendar. When a stream moves, drag its message, or delete it.

[Schedule your stream announcements for free](https://app.postmovo.com/register)

[The Free plan](/pricing) covers three channels with 10 scheduled messages each, which is enough for Discord, Bluesky and your own [Twitch chat](/channels/twitch). In your chat, PostMovo can send a message at a set time, for example "Clip contest closes in ten minutes". Under **Platform settings**, **Send as** turns it into a colored announcement.

What it does not do: it does not notice when you go live, so it does not replace the bot. A scheduled message also goes out when your internet is down. And messages sent through a Discord webhook ping nobody, which is right for the morning and wrong for "live now".

## Message templates

Say what happens, when, and what is special today. Discord shows the time in each reader's own time zone if you use its [timestamp code](/blog/how-to-schedule-discord-announcements). Replace the numbers in the codes with your own.

For the morning of a stream day:

```text
Tonight at <t:1798833600:t>: first try at the ice temple, no guide.
If I die ten times, chat picks my outfit for the week.
Link: twitch.tv/yourname
```

For the bot, when you go live:

```text
@Live We are on. Ice temple, attempt one.
twitch.tv/yourname
```

For the day after:

```text
Nine deaths, one win. Best moment: (clip link)
Next stream: Thursday, <t:1799352000:t>. Bring ideas for the boss.
```

When a stream is canceled:

```text
No stream tonight, my voice is gone. We continue on Thursday at the same time.
```

The last one matters most. People forgive a canceled stream. They do not forgive waiting for nothing.

> **Tip:** Name one thing that can only happen today. "Playing some games" gives nobody a reason to come at eight.

## A timetable for a stream day

| When             | Where                       | What                                         | Who sends it         |
| ---------------- | --------------------------- | -------------------------------------------- | -------------------- |
| The day before   | Discord #announcements      | What is planned, with the time code          | Scheduled            |
| Morning          | Bluesky or Mastodon         | One picture or clip from last time, the time | Scheduled            |
| 1 hour before    | Discord #general            | A question about the stream                  | You                  |
| 5 minutes before | Twitch                      | Title, category and tags checked             | You                  |
| Start            | Discord #live               | "Live now" with link and @Live               | Bot                  |
| Start            | Bluesky                     | Live badge on your profile                   | You                  |
| End              | Twitch                      | Raid another channel                         | You                  |
| Next day         | Discord and social networks | Best clip, date of the next stream           | Scheduled or by hand |

The **Bluesky live badge** was [opened to everyone](https://www.engadget.com/social-media/blueskys-live-now-badge-is-available-to-everyone-223335221.html) in January 2026. Open the menu on your profile, choose Go Live and paste your Twitch link. You choose how long it stays, [from five minutes to four hours](https://github.com/bluesky-social/social-app/blob/main/src/features/liveNow/components/GoLiveDialog.tsx).

**TikTok and YouTube Shorts** are for clips, not for "live now". A clip can bring people for weeks, while a live alert is old after three hours. [How to grow on Twitch](/blog/how-to-grow-on-twitch) shows how to use them.

## What Twitch does by itself

- **The go-live notification.** Twitch tells followers when you start, and you can [write your own text](https://blog.twitch.tv/en/2017/11/09/customize-your-go-live-notifications-8701515652a4). When Twitch introduced this, the limit was 140 characters.
- **The schedule.** In the Creator Dashboard, open Settings › Channel › Schedule and add your streams. Twitch shows them [on the Following page and in search](https://help.twitch.tv/s/article/channel-page-setup?language=en_US).

In December 2025 Twitch gave viewers [four notification settings](https://blog.twitch.tv/en/2025/12/11/giving-you-more-control-over-your-notifications): Always, Go Live Only, Personalized and Off. With Personalized, people who have not watched you for months stop getting your alerts. Ask your regulars to choose Always. On your own Discord server, you decide what is sent.

## Mistakes to avoid

- **Two bots for the same alert.** Double messages look careless.
- **The alert in #general.** It interrupts conversations. Give it its own channel.
- **The same text every day.** Let the bot insert your stream title, and write a good title.
- **No word about the end.** Tell people when the next stream is, on stream and the day after.

If you stream on two platforms, decide which link you send. Twitch does not allow you to send viewers from your stream to another platform's copy of it. The rules are in [Twitch vs Kick](/blog/twitch-vs-kick).

## Frequently asked questions

### How do I make Discord announce when I go live on Twitch?

Add an alert bot such as Streamcord or Sapphire to your server, connect your Twitch name, choose a channel and write the message. Discord has no built-in alert for this.

### What is the best free Twitch notification bot for Discord?

Streamcord and Sapphire both offer Twitch alerts for free. Streamcord also covers YouTube and Kick, and Sapphire keeps the message up to date during the stream.

### Can I schedule a stream announcement on Discord?

Not in Discord itself. Connect the channel to a scheduler through a webhook. PostMovo does this on its Free plan, with up to 10 waiting messages per channel.

### Should I use @everyone when I go live?

Better not. Make a role that people can choose, and ping that role.

### When should I announce my stream?

Once the day before or in the morning, and once when you start. The early message lets people plan, and the live alert reminds them.
