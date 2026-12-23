To announce a Twitch stream on Discord automatically, add a bot such as Streamcord or Sapphire to your server, choose your Twitch channel, and pick the Discord channel for the alerts. Every time you go live, the bot posts a message with a link. Twitch and Discord do not do this by themselves.

An alert only reaches people who are free at that minute. So the better setup has two parts: a bot for "live now", and a message you write earlier in the day. Below are both, with texts to copy and a timetable.

## What Twitch does by itself

Set these up first. They cost nothing and need no Discord.

- **The go-live notification.** Twitch tells followers when you start. You can [write your own text](https://blog.twitch.tv/en/2017/11/09/customize-your-go-live-notifications-8701515652a4) for it. When Twitch introduced this, the limit was 140 characters.
- **The schedule.** In the Creator Dashboard, open Settings › Channel › Schedule and add your streams. Twitch shows them [on the Following page and in search](https://help.twitch.tv/s/article/channel-page-setup?language=en_US).

One change matters here. In December 2025 Twitch gave viewers [four notification settings](https://blog.twitch.tv/en/2025/12/11/giving-you-more-control-over-your-notifications): Always, Go Live Only, Personalized and Off. With Personalized, people who have not watched you for months stop getting your alerts. Ask your regulars on stream to choose Always. It takes them ten seconds.

This is also why a Discord server is worth the work. You decide what is sent there.

## Automatic: a bot that posts when you go live

| Bot                                                             | Price                             | Good to know                                          |
| --------------------------------------------------------------- | --------------------------------- | ----------------------------------------------------- |
| [Streamcord](https://streamcord.io)                             | Free, Pro from $2.99 a month      | Twitch, YouTube and Kick, can filter by game or title |
| [Sapphire](https://sapph.xyz)                                   | Free                              | Updates the message while you are live                |
| [MEE6](https://mee6.xyz/en/plugins/twitch)                      | Twitch alerts are part of Premium | Custom text, can ping a role                          |
| [Moobot](https://moo.bot/docs/using-your-twitch-bot-on-discord) | Part of the Moobot chat bot       | Links the recording after the stream                  |

The setup is similar for all of them:

1. Open the bot's website and choose Add to Discord. You need the right to manage the server.
2. Read the permissions it asks for. An alert bot needs to see and write in one channel. It does not need to be an administrator.
3. In the bot's dashboard, choose Twitch alerts and enter your Twitch name.
4. Pick the channel, for example #live.
5. Write the message and choose who gets a ping.
6. Go live for two minutes as a test. Check the link on a phone.

### Can IFTTT do it?

It can, with [a ready-made rule](https://ifttt.com/applets/qhCgst6R-announce-twitch-streams-to-discord-for-streamers). But the free plan [looks for new events about once an hour](https://ifttt.com/plans). An alert that arrives when the stream is half over is of little use. A bot is the better choice.

## Ping a role, not everyone

Make a role called Live and let people pick it themselves. Then the bot mentions @Live and only reaches those who want it. If you ping @everyone four times a week, people mute the server and miss the important news too. More on roles and structure is in [Discord marketing](/blog/discord-marketing).

## By hand: the message that brings people

A bot says that you are live. It does not say why somebody should come. Write one message earlier in the day with three things: what happens, when, and what is special today.

Discord can show the time in each reader's own time zone if you use its [timestamp code](/blog/how-to-schedule-discord-announcements). That saves a lot of "is that 8 pm my time?".

### Message templates

For the morning or noon of a stream day:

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

The last one is short and important. People forgive a canceled stream. They do not forgive waiting for nothing. Replace the numbers in the time codes with your own.

> **Tip:** Name one thing that can only happen today. "Playing some games" gives nobody a reason to come at eight.

## A timetable for a stream day

This is a plan to start from. Move the times to fit your viewers.

| When             | Where                       | What                                         | Who sends it        |
| ---------------- | --------------------------- | -------------------------------------------- | ------------------- |
| The day before   | Discord #announcements      | What is planned, with the time code          | Prepared            |
| Morning          | Bluesky, Mastodon or X      | One picture or clip from last time, the time | Prepared            |
| 1 hour before    | Discord #general            | A question about the stream                  | You                 |
| 5 minutes before | Twitch                      | Title, category and tags checked             | You                 |
| Start            | Discord #live               | "Live now" with link and @Live               | Bot                 |
| Start            | Bluesky                     | Live badge on your profile                   | You                 |
| End              | Twitch                      | Raid another channel                         | You                 |
| Next day         | Discord and social networks | Best clip, date of the next stream           | Prepared or by hand |

## Bluesky, Mastodon and other places

**Bluesky** has a live badge for streamers. In January 2026 it was [opened to everyone](https://www.engadget.com/social-media/blueskys-live-now-badge-is-available-to-everyone-223335221.html). Open the menu on your profile, choose Go Live and paste your Twitch link. Your profile picture then gets a live mark that leads to the stream. You choose how long it stays, [from five minutes to four hours](https://github.com/bluesky-social/social-app/blob/main/src/features/liveNow/components/GoLiveDialog.tsx). Write a normal post as well, with a clip. The rest is in [how to grow on Bluesky](/blog/how-to-grow-on-bluesky).

**Mastodon** needs a post with a hashtag for the game and a picture with a description.

**Telegram** works well for regulars, because each post rings their phone. Keep it to one message per stream.

**TikTok, YouTube Shorts and Instagram** are for clips and not for "live now". A clip can bring people for weeks, while a live alert is old after three hours. [How to grow on Twitch](/blog/how-to-grow-on-twitch) shows how to use clips for that.

If you stream on two platforms, decide which link you send. Twitch does not allow you to send viewers from your stream to another platform's copy of it. We explain the rules in [Twitch vs Kick](/blog/twitch-vs-kick).

## Prepare the planned messages in one go

The three prepared messages in the timetable are the same work every week, so do them together on Sunday. Discord has no "send later" function. You need a tool for it.

We make one, so judge for yourself. In [PostMovo](/channels/discord) you connect a Discord channel, Bluesky, Mastodon or Telegram, write the messages for the week and give each its time. It can also send a message or a colored announcement into [your own Twitch chat](/channels/twitch) at a set time, for example "Clip contest closes in ten minutes". [The Free plan](/pricing) covers three channels.

What it cannot do: it does not notice when you go live, so it does not replace the bot. It also sends at the planned time even if your internet is down. Move or delete the messages when plans change. Messages sent through a Discord webhook do not ping roles either, which is one more reason to leave the live alert to a bot.

## Mistakes to avoid

- **Two bots for the same alert.** Pick one. Double messages look careless.
- **The alert in #general.** It interrupts conversations. Give it its own channel.
- **The same text every day.** After a week nobody reads it. Let the bot insert your stream title, and write a good title.
- **No word about the end.** Tell people when the next stream is, on stream and the day after.

## Frequently asked questions

### How do I make Discord announce when I go live on Twitch?

Add an alert bot such as Streamcord or Sapphire to your server, connect your Twitch name, choose a channel and write the message. Discord has no built-in alert for this.

### What is the best free Twitch notification bot for Discord?

Streamcord and Sapphire both offer Twitch alerts for free. Streamcord also covers YouTube and Kick, and Sapphire keeps the message up to date during the stream.

### Can I announce a stream without a bot?

Yes. Post it by hand, or use a webhook with a scheduling tool for a message at a fixed time. Neither notices if you start late.

### Should I use @everyone when I go live?

Better not. Make a role that people can choose, and ping that role.

### When should I announce my stream?

Once the day before or in the morning, and once when you start. The early message lets people plan, and the live alert reminds them.
