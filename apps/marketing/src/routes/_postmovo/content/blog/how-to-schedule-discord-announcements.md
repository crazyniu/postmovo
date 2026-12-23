Your release goes out at 9 am in Berlin, the community call starts at 8 pm in New York, and someone has to be awake to post about both in the server. Discord has no send-later button for ordinary messages, so most communities end up with a moderator setting an alarm. This guide shows how to schedule Discord messages and announcements instead, what Discord limits you to, and how to write an announcement people read.

## Can you schedule a message in Discord?

Not with Discord alone. At the time of writing, the Discord app has no way to write a normal message now and have it posted later. What it does have is Events: a server feature for voice, stage or outside events with a start time, a description and an Interested button. Events are useful, and they are not the same thing. An event sits in the event list. An announcement is a message in a channel that people scroll past and react to.

To post a message at a set time, you need one of these:

- **A scheduling tool connected through a webhook.** A webhook is a private address that lets an outside tool post into one channel. Setup takes a minute, and the tool cannot read anything in your server.
- **A bot with a scheduling command.** Many community bots can do this. You add the bot to the server, give it permissions, and type the schedule as a command.
- **Your own script.** If you write code, you can call the webhook yourself from a scheduled job.

The rest of this guide uses the first route, because it is the simplest to set up and the easiest to hand to someone who does not moderate the server.

## What to know about Discord messages first

- **Length:** a message holds up to 2,000 characters. Longer news needs a link or a second message.
- **Attachments:** up to 10 files in one message. The size limit for each file depends on the server, so keep images and clips small. PostMovo keeps each file to 10 MB so that it works on any server.
- **Formatting:** Discord reads Markdown. `**bold**`, `# Heading` and `- list item` all work in a scheduled message, the same as when you type them.
- **Announcement channels:** community servers can have announcement channels that other servers follow. A message reaches the followers only after it is published, so check a scheduled message in such a channel and publish it by hand if it still shows the Publish button.
- **Webhook messages have their own name.** A message sent through a webhook appears under the webhook’s name and picture, which you choose when you create it. Name it after your project so people trust it.

## How to schedule Discord announcements with PostMovo

Discord is one of the networks open in PostMovo today, and it works on [the Free plan](/pricing).

1. In Discord, open the channel you announce in and choose Edit Channel, then Integrations, then Webhooks.
2. Create a webhook, give it a name and a picture, and copy the Webhook URL. You need the Manage Webhooks permission for this.
3. In PostMovo, choose Connect a channel, pick [Discord](/channels/discord) and paste the URL. PostMovo checks that the channel answers before it saves the address, and stores it encrypted.
4. Set posting times and a time zone for this channel if you announce on a rhythm, for example every Friday at 5 pm.
5. Start a new post, choose the Discord channel and write the announcement. Add images or a short clip if you need them.
6. Choose Add to Queue for the next free posting time, or Custom time to pick the exact date and minute.
7. Check [the calendar](/features/publish). You can drag the announcement to a new time in the day and week views.

One webhook posts to one channel. If you announce in two channels, for example #announcements and #releases, create a webhook in each and connect both. They show up in PostMovo as two channels with their own queues.

> **Tip:** Treat a webhook URL like a password. Anyone who has it can post in that channel. If it leaks, delete the webhook in Discord, create a new one and reconnect it.

PostMovo publishes to Discord. It does not read the channel, so replies and reactions stay in Discord, and Discord does not appear in the comment inbox or in Insights.

## Show the time in every member’s time zone

“The call starts at 8 pm” is wrong for most of an international server. Discord has a small feature that fixes this: a timestamp tag that each member sees in their own local time.

```text
Community call starts <t:1767225600:F> (<t:1767225600:R>)
```

The number is the moment as a Unix timestamp, which any online converter will give you. The letter after it sets the format: `F` shows the full date and time, `t` shows only the time, and `R` shows a countdown such as “in 3 hours”. The tag works in scheduled messages too, because Discord turns it into a local time when each member reads it.

## Write an announcement people read

Announcement channels fill up fast, and members learn to skim. A few habits help.

- Put the news in the first line. “Version 2.4 is out” beats “Hey everyone, hope you are having a great week”.
- Say what the reader should do: update, join, vote, read. One action for each message.
- Keep it short and link to the details. A changelog belongs on a page, with the three highlights in the message.
- Use one emoji or one bold line to mark the type of news, and keep it the same every time. Members start to recognise release notes at a glance.
- Send recurring news at the same time each week. A digest every Friday is easier to follow than five small messages on random days.

## Be careful with @everyone

A ping to the whole server is the fastest way to get an announcement read and the fastest way to get your server muted. Keep it for news that really is for everyone, such as an outage or a major release.

Announcements sent through the webhook connection do not ping anyone. If you type @everyone or a role name in the text, the words appear but no notification goes out. That is a safe default for scheduled messages, since nobody is watching when they post. When a message must ping people, send that one by hand, or post the scheduled message first and follow it with a short manual ping.

## Ideas for what to schedule

- Release notes and changelog highlights, timed with the release.
- A reminder a day before and an hour before a community call or a stream.
- A weekly digest of what shipped, what is next and where help is wanted.
- Recurring prompts, such as a Monday “what are you working on” thread starter.
- Seasonal notices: holiday support hours, maintenance windows, event sign-ups.

If your team already posts news to other networks, add the Discord channel to the same post and give it its own, more casual version. Developers can also create the announcement from a release script with [the PostMovo CLI](https://postmovo.com/docs/automate/cli), or ask [an AI assistant connected over MCP](/agents) to draft it from the changelog and leave it as a draft for review.

## Mistakes to avoid

- **Pasting the same text you used elsewhere.** A LinkedIn post reads stiffly in a Discord server. Shorten it and write the way your members talk.
- **Stating a time without a zone.** Use the timestamp tag, or name the zone.
- **Scheduling into a channel you later archive or rename.** Deleting the channel or its webhook breaks the connection. Reconnect after any server clean-up.
- **Scheduling far ahead and forgetting.** A message about an event that was moved will still go out. Look at the queue whenever plans change.

For the server around the announcements, see [Discord marketing for small brands](/blog/discord-marketing). Streamers find templates in [how to announce a Twitch stream on Discord](/blog/announce-twitch-stream-on-discord).

## Frequently asked questions

### Does Discord have a built-in way to schedule messages?

No. At the time of writing, Discord offers scheduled Events but no send-later option for ordinary messages. To post a message at a set time you need a scheduling tool, a bot or your own script.

### Do I need to add a bot to my server?

Not for the route in this guide. A webhook is enough, and it can only post into the one channel it was created in. It cannot read messages or see your members.

### Can I schedule images and videos in a Discord message?

Yes. A message can carry up to 10 attachments next to its text. Keep every file small, since the size limit depends on the server. PostMovo accepts files of up to 10 MB each for Discord.

### Will a scheduled announcement reach servers that follow my announcement channel?

Followers receive a message once it is published from the announcement channel. Check the scheduled message after it posts and use Publish if the button is still there.

### Is scheduling Discord announcements free in PostMovo?

Yes, within the Free plan: up to three channels and 10 scheduled posts per channel. Each Discord webhook you connect counts as one channel.
