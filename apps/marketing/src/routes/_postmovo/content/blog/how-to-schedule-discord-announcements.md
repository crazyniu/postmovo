Discord has no send-later button for ordinary messages. To schedule a Discord message or announcement, connect the channel to a scheduler through a webhook, write the message and give it a time. PostMovo does this, and the setup takes a minute or two.

## What Discord can and cannot do by itself

Discord has **Events**: a start time, a description and an Interested button for a voice, stage or outside event. An event sits in the event list. An announcement is a message in a channel, and Discord does not send that one later.

For a message at a set time there are three ways:

| Way                             | Good for                          | Weak point                                  |
| ------------------------------- | --------------------------------- | ------------------------------------------- |
| A scheduler with a webhook      | Planned news, a queue, a calendar | Posts at the planned time, whatever happens |
| A bot with a scheduling command | Moderators who like commands      | The bot needs permissions in your server    |
| Your own script                 | Developers                        | You look after it                           |

A webhook is a private address that lets an outside tool post into one channel. The tool cannot read anything in your server, and nobody needs a moderator's password.

## Schedule a Discord message in PostMovo

[Discord](/channels/discord) is open on every plan.

1. In Discord, open the channel you announce in. Choose **Edit Channel**, then **Integrations**, then **Webhooks**. You need the Manage Webhooks permission.
2. Create a webhook, give it your project's name and picture, and copy its URL. Members see that name above every message.
3. In PostMovo, open **Connections**, choose **New connection**, then **Connect** beside Discord, and paste the URL. The channel appears under **Connections**.
4. Choose **Create post** and write the announcement. Add images or a short clip with **Add photos** or **Add a video**.
5. Under **When to post**, choose **Schedule**, set **Date and time**, for example Friday at 5 PM, and choose **Schedule for 1 channel**.
6. Open **Posts → All posts**, view **Calendar**. The announcement stands on its day, and you can drag it when the release moves.

Discord publishes the message under your webhook's name. In PostMovo it reads **Published**, with its result.

[Connect your Discord channel for free](https://app.postmovo.com/register)

One webhook posts to one Discord channel, so #announcements and #releases count as two of the five channels in [Essentials](/pricing). If you manage the server, you can install the PostMovo bot instead of pasting a webhook; the connect dialog offers both.

> **Tip:** Treat a webhook URL like a password. Anyone who has it can post in that channel. If it leaks, delete the webhook in Discord, create a new one and connect it again.

PostMovo publishes to Discord and does not read the channel. Replies and reactions stay in Discord, and the channel has no numbers in Analytics.

### News on a fixed rhythm

For a digest every Friday, skip the fixed date. Open **Posts → Queues**, choose **Configure** in the channel's row, add the posting time once, for example Friday at 17:00, and choose **Queue** under **When to post** for every digest. Four digests in the queue are four Fridays planned.

## Limits of a Discord message

| What       | Limit                                                  |
| ---------- | ------------------------------------------------------ |
| Text       | 2,000 characters                                       |
| Images     | 10 in one message                                      |
| Video      | 1, as MP4, MOV or WebM                                 |
| File size  | 10 MB each in PostMovo, so that it works on any server |
| Formatting | Markdown: `**bold**`, `# Heading`, `- list item`       |

Longer news needs a link or a second message. A clip over 10 MB is better as a link to YouTube.

**Announcement channels** that other servers follow have one more step. A message reaches the followers only after it is published. Look at the first scheduled message in such a channel, and press Publish by hand if the button is still there.

## Show the time in every member's time zone

"The call starts at 8 pm" is wrong for most of an international server. Discord has a timestamp tag that each member sees in their own local time:

```text
Community call starts <t:1798833600:F> (<t:1798833600:R>)
```

The number is the moment as a Unix timestamp, here January 1, 2027 at 20:00 UTC. Any online converter gives you one. The letter sets the format: `F` shows the full date and time, `t` only the time, and `R` a countdown such as "in 3 hours". The tag works in scheduled messages too, because Discord turns it into a local time when each member reads it.

## Pings: leave @everyone out of a scheduled message

A message sent through a webhook in PostMovo does not ping anyone. If you type @everyone or a role name, the words appear and no notification goes out. That is a safe default, since nobody is watching when the message posts.

When a message must ping people, let the scheduled one go out first and follow it with a short ping by hand. Keep @everyone for news that is for everyone, such as an outage. A server that pings every week gets muted.

## Write an announcement people read

- Put the news in the first line. "Version 2.4 is out" beats "Hey everyone, hope you are having a great week".
- Say what to do: update, join, vote or read. One action per message.
- Give three highlights and link to the rest. A changelog belongs on a page.
- Start every release note the same way, so that members recognize it.

This one can be copied:

```text
**Version 2.4 is out**
- Search finds messages in closed threads
- Dark mode on Android
- 14 fixes, all in the changelog
Update today, then tell us in #feedback what broke: https://example.com/changelog
```

## What to put in the queue

- Release notes, timed with the release.
- A reminder one day and one hour before a community call. For a stream, use [these Discord templates for Twitch](/blog/announce-twitch-stream-on-discord).
- A weekly digest: what shipped, what is next, where help is wanted.
- A prompt every Monday, such as "What are you working on this week?"
- Support hours on holidays, and maintenance windows.

The same news often goes to [Telegram](/blog/how-to-schedule-telegram-channel-posts) or Bluesky. Add those channels to the post, turn on **Write a different text** in the Discord row, and write that version the way your members talk.

Look at the queue whenever plans change. A message about an event that was moved goes out all the same. How the server around the announcements is built is in [Discord marketing for small brands](/blog/discord-marketing).

## Frequently asked questions

### Does Discord have a built-in way to schedule messages?

No. At the time of writing, Discord offers scheduled Events and no send-later option for ordinary messages. For a message at a set time you need a scheduling tool, a bot or your own script.

### Do I need to add a bot to my server?

No. A webhook is enough, and it can only post into the one channel it was created in. It cannot read messages or see your members.

### Can I schedule images and videos in a Discord message?

Yes. In PostMovo a Discord message carries up to 10 images or one video, with up to 10 MB per file.

### Will a scheduled announcement reach servers that follow my announcement channel?

Followers receive a message once it is published from the announcement channel. Check the message after it posts, and use Publish if the button is still there.

### Can I schedule Discord messages for free?

Discord has no scheduler of its own. PostMovo is free for the first {{trial}} days and costs from {{essentials}} a month for five channels after that. Each webhook you connect counts as one channel.
