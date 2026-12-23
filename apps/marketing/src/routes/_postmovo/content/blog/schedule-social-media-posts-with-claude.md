Claude is good at the part of social media that eats the evening: turning rough notes into a post for each network. What it cannot do alone is reach your accounts or wait until Thursday morning. Connect it to a scheduler and it can do both parts, while you keep the last word.

This guide sets up the connection, walks through a first post, and gives you prompts for a normal week.

## Can Claude post to social media?

Not on its own. Claude has no access to your channels and does nothing once a conversation has ended.

With a connector it can. Claude talks to a scheduling tool over MCP, a common standard for connecting AI assistants to other apps. The scheduler holds your channels and publishes at the set time. [What MCP means](/blog/what-is-mcp-for-social-media) is a short read if the word is new.

Who does what:

| Claude                                 | PostMovo                              | You                  |
| -------------------------------------- | ------------------------------------- | -------------------- |
| Reads your notes and writes the drafts | Stores drafts, schedule and media     | Connect the channels |
| Looks at the calendar and finds gaps   | Checks each network's limits          | Read and approve     |
| Schedules when you ask                 | Publishes on time, with Claude closed | Answer the comments  |

## What you need

- A Claude account that allows custom connectors. In a company account, an owner may have to add or allow the connector first.
- A PostMovo account. The connection works on every plan, [the Free plan included](/pricing).
- At least one channel connected in PostMovo. You do that yourself in the browser. Claude cannot sign in to a network for you. [The channels page](/channels) shows which networks are open today.

## Connect Claude to PostMovo

You do this once.

1. In Claude, open Customize › Connectors. Some versions show it as Settings › Connectors.
2. Choose Add custom connector. Name it PostMovo and paste the address below.
3. Choose Connect and sign in to PostMovo. Leave the client ID and the secret empty.
4. Read what Claude will be able to do, pick the workspace if you have several, and choose Allow access.
5. In a conversation, turn PostMovo on in the connector controls.

```text
https://app.postmovo.com/mcp
```

Check it with a request that changes nothing:

```text
Show me everything scheduled this week in PostMovo.
```

Do you use Claude Code? The setup is a single command, and [posting from the terminal](/blog/post-from-the-terminal-with-claude-code) covers it. The [Claude page](/agents/claude) has the steps for the other apps.

## Your first post, in two steps

Do not ask for everything at once. First a draft:

```text
Write a post about our new opening hours: from January we are open
on Saturdays from 9 to 14. Make one version for my Mastodon channel
and one for my Telegram channel. Plain tone, no hashtags.
Create it in PostMovo as a draft. Do not schedule it.
```

Open PostMovo, go to Publish › Drafts and read both versions. Change what you want, there or by telling Claude. Then:

```text
Validate that draft. If it passes, schedule it for Friday at 9:00
in my workspace time zone and tell me the exact time you saved.
```

“Validate” is worth the extra word. PostMovo then checks the text and the media against the limits of each network, and Claude reports what does not fit before anything is scheduled.

## Prompts for a normal week

### Monday: plan

```text
Here are my notes for this week: [paste].
Suggest five posts. For each: the channel, the point in one
sentence, and the first line. Do not create anything yet.
```

Cross out what you do not like. Then:

```text
Create posts 1, 3 and 4 as drafts, with a version for each channel
we discussed. Use only facts from my notes. If something is
missing, ask me instead of filling the gap.
```

The last sentence matters. Claude writes smoothly, and a smooth sentence with an invented number is hard to spot.

### Tuesday: use what you already have

```text
Here is our latest article: [paste].
Pull out the two points a stranger would find useful. Write one
post for each. Save them as drafts and quote the sentence of the
article each one is based on.
```

### Wednesday: fill the queue

```text
Add the approved drafts to the queue. Tell me when each channel
will publish them.
```

The queue gives each post the next free posting time of its channel, so you do not have to name an hour.

### Thursday: comments

```text
List the unread comments in my workspace and sort them into
questions, praise and complaints. Suggest an answer for the
questions. Do not reply to anyone.
```

Send the answers yourself, at least at the start.

### Friday: numbers

```text
Compare my posts from the last 7 days with the 7 days before.
Which one did best, by engagement rate? Give me one thing to try
next week, and say how sure you are.
```

## Teach Claude your voice

A general request gets a general post. Three things fix that.

- **Show, do not describe.** Paste five of your own posts that you like and say “write like this”. It works better than “friendly but professional”.
- **List what you never say.** Words, phrases, emoji, hashtags. Short lists are followed well.
- **Keep it in a project.** In Claude, a project can hold instructions and files. Put your examples, your word list and your facts there, so that every conversation starts with them.

A starting point for the instructions:

```text
You help me draft posts for [name of business].
Readers: [who they are].
Voice: short sentences, concrete, no exclamation marks.
Never use: [your list].
Facts you may use: the file "facts" in this project. If a fact is
not there, ask me.
Always create drafts. Schedule only when I write "schedule".
```

## Stay in control

- **Start with read-only access.** It is enough for plans, gaps and reports. Switch to full access when you want drafts in PostMovo.
- **Limit it to one workspace** if you run several brands.
- **Say where to stop** in every request: “stop after creating the draft”.
- **Check what it did.** PostMovo marks posts an assistant created, and lists recent assistant activity under Settings › API.
- **Disconnect with one click** under Settings › Integrations. The posts stay.

Claude also asks before it uses a tool, depending on your settings. Leave that on for actions that write.

## What it cannot do

- It cannot connect or reconnect a channel.
- It can only post where PostMovo can. If a network is not open yet, Claude cannot change that.
- It does not know today's news or your prices unless you tell it.
- On the Free plan, each channel holds up to 10 scheduled posts, so a large batch stops there.

If the drafts sound like everyone else's, read [how to write posts with AI in your voice](/blog/write-social-media-posts-with-ai).

## Frequently asked questions

### Can Claude schedule social media posts?

Yes, when it is connected to a scheduling tool over MCP. Claude writes the post and sets the time, and the tool publishes it. Claude does not have to be open at that time.

### Is it free?

The PostMovo side is: the MCP server is part of every plan, and the Free plan covers three channels. Whether you can add a custom connector depends on your Claude account.

### Will Claude post something without asking me?

It does what your request says. Ask for drafts and nothing goes out. With read-only access it cannot create or publish anything at all.

### Can Claude add pictures or videos?

It can use files from your PostMovo media library, so upload them first and give them clear names. You can also add the file to the draft yourself.

### Does this work for YouTube Shorts?

Yes. There is a separate walkthrough for [a week of Shorts with Claude](/blog/schedule-youtube-shorts-with-claude).
