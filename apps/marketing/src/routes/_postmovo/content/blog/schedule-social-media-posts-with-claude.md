Claude can schedule social media posts once you connect it to a scheduler: it writes the drafts and sets the times, and the scheduler publishes them. With PostMovo you paste one address into Claude and sign in, on every plan. About ten minutes later the first draft waits for your approval.

## Who does what

Claude has no access of its own to your channels, and it does nothing once a chat has ended. The connection closes that gap over MCP, [the standard AI assistants use to work with other apps](/blog/what-is-mcp-for-social-media).

| Claude                                        | PostMovo                              | You                  |
| --------------------------------------------- | ------------------------------------- | -------------------- |
| Turns your notes into a post for each channel | Keeps drafts, media and the calendar  | Connect the channels |
| Finds gaps in the week                        | Checks each network's limits          | Read and approve     |
| Schedules when you ask                        | Publishes on time, with Claude closed | Answer the comments  |

## Connect Claude in ten minutes

You need a Claude account that allows custom connectors. In a company account, an owner may have to allow the connector first.

1. Sign up for PostMovo and connect one channel: choose **New connection** on the **Connections** page, pick the network and sign in there. Instagram, LinkedIn, YouTube, TikTok, Bluesky and [22 more networks](/channels) are on the list. Claude cannot do this step for you.
2. In Claude, open **Customize › Connectors**, or **Settings › Connectors** in versions that use that name. Choose **Add custom connector**.
3. Name it PostMovo and paste the address below. Leave the client ID and the secret empty.
4. Choose **Connect** and sign in to PostMovo. Read what Claude will be able to do, pick the workspace if you have several, and choose **Allow access**.
5. Start a chat and turn PostMovo on in the connector controls.

```text
https://mcp.postmovo.com
```

Begin with a request that changes nothing:

```text
Show me everything scheduled this week in PostMovo.
```

On the first day the right answer is an empty week. If Claude says it has no such tool, PostMovo is not turned on in that chat.

## Your first post: a draft, then a time

Ask for the draft alone. Name the channels, give the facts and say where to stop.

```text
Write a post about our new opening hours: from January we are open
on Saturdays from 9 to 14. Make one version for my Mastodon channel
and one for my Telegram channel. Plain tone, no hashtags.
Create it in PostMovo as a draft. Stop after creating the draft.
```

1. In PostMovo, open **Posts → All posts**, filter by the status **Draft** and select the post. Each channel has its own row.
2. Fix what you want there, or tell Claude what to change.
3. Send the second request:

```text
Validate that draft. If it passes, schedule it for Friday at 9:00
in my workspace time zone and tell me the exact time you saved.
```

"Validate" is worth the extra word. PostMovo then checks the text and the media against the limits of each network, and Claude tells you what does not fit before anything is scheduled. The post now stands on the calendar, marked **Created with Claude** in its details, and it goes out on Friday whether Claude is open or not.

{{status:instagram,linkedin}}

[Connect Claude to your calendar for free](https://app.postmovo.com/register)

## A normal week in four requests

### Monday: plan, then draft

```text
Here are my notes for this week: [paste].
Suggest five posts. For each: the channel, the point in one
sentence, and the first line. Do not create anything yet.
```

Cross out what you do not like. Then:

```text
Create posts 1, 3 and 4 as drafts, with a version for each channel.
Use only facts from my notes. If something is missing, ask me
instead of filling the gap. Stop after creating the drafts.
```

The sentence about missing facts matters most. Claude writes smoothly, and an invented number in a smooth sentence is hard to spot.

### Tuesday: fill the queue

```text
Validate the drafts I approved: 1 and 3. Add them to the queue and
tell me when each channel will publish them.
```

The queue gives each post the next free posting time of its channel, so you never have to name an hour. You set those times once, under **Posts → Queues**.

### Thursday: comments

```text
List the unread comments in my workspace and sort them into
questions, praise and complaints. Suggest an answer for each
question. Do not reply to anyone.
```

Send the answers yourself. Claude can post replies too, but a person who asked you something expects you.

### Friday: numbers

```text
Read the results of my posts from the last 7 days. Which one did
best on each channel? Give me one thing to try next week, and say
how many posts that idea is based on.
```

## Give Claude your rules once

A project in Claude holds instructions and files, so you do not repeat them in every chat. Start with this and add a file with your facts:

```text
You help me draft posts for [name of business].
Readers: [who they are].
Voice: short sentences, concrete, no exclamation marks.
Never use: [your list].
Facts you may use: the file "facts" in this project. If a fact is
not there, ask me.
Always create drafts in the PostMovo workspace [name].
Schedule only when I write "schedule".
```

Two of your own posts in the same project teach more than any list of adjectives. [How to build a voice sample](/blog/write-social-media-posts-with-ai) takes a quarter of an hour.

## What keeps a mistake private

- **A draft cannot go out by itself.** Creating a post never schedules or publishes it, even when your request mentions a time.
- **Publishing at once needs a second confirmation** from the assistant. Scheduling does not, so say "draft" whenever you mean draft.
- **YouTube waits for your click.** A video or a reply to a comment goes out there only after you have approved it in PostMovo.
- **Claude can ask you before it uses a tool.** Leave that on for everything that writes.
- **You see what it did.** **Post details** names the assistant, and **Logs** lists every call it made.
- **One button ends it.** **Disconnect** under **Settings → Integrations** takes the access away at once. The posts stay.

If several people work on your channels, the Team plan has a stricter lock: with **Require approval for every post** nothing goes out before an approver has read it, whoever wrote it.

## What Claude cannot do here

- Connect or reconnect a channel, or see the password of a social account.
- Know today's prices, dates or news unless you paste them.
- Take a large video from the chat. Upload it to the **Media library** first and give the file a clear name. [A week of Shorts with Claude](/blog/schedule-youtube-shorts-with-claude) works that way.
- Go past [your plan](/pricing), for example its number of X posts a month.

## Frequently asked questions

### Can Claude post to social media?

Yes, through a scheduling tool connected over MCP. Claude writes the post and sets the time, and the tool publishes it. Without such a connection Claude can only write the text.

### Is it free to schedule posts with Claude?

The PostMovo side is, for the first {{trial}} days, and plans start at {{essentials}} a month after that. The connection is part of every plan. Whether you can add a custom connector depends on your Claude account.

### Will Claude post something without asking me?

It does what your request says. Ask for drafts, and nothing goes out until you or a later request schedules them.

### Does this work in Claude Desktop and Claude Code?

Yes. Claude Desktop uses the same connector under **Settings › Connectors**. In Claude Code it is one command, and [your changelog becomes the source](/blog/post-from-the-terminal-with-claude-code).

### Which AI assistants work besides Claude?

[ChatGPT](/blog/schedule-social-media-posts-with-chatgpt), Cursor, Codex, Gemini CLI, Perplexity and [others](/agents) connect to the same address.
