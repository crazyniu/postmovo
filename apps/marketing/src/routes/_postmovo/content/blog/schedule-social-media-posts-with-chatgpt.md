ChatGPT cannot schedule social media posts by itself, but it can through a scheduler you connect to it. You turn on Developer mode, add PostMovo's address and sign in. From then on the posts ChatGPT writes land in your drafts and on your calendar, and nobody has to copy and paste them into each network.

## What changes once ChatGPT is connected

| Without a connection                 | With PostMovo connected                                        |
| ------------------------------------ | -------------------------------------------------------------- |
| You copy each post into each network | ChatGPT saves a draft with a version per channel               |
| It guesses what you have planned     | It reads your real queue                                       |
| A time in the chat is only text      | The time is stored, and PostMovo publishes with ChatGPT closed |
| It cannot see results                | It reads the numbers of your posts                             |

You still connect the channels and read the drafts. PostMovo has no AI writer of its own: the words come from ChatGPT, the calendar and the publishing from PostMovo.

## Connect ChatGPT to PostMovo

You need a ChatGPT account or workspace that allows Developer mode and custom connections. In a company workspace, an administrator may control both.

1. Sign up for PostMovo and connect a channel with **+** beside **Channels**. Instagram, Facebook, LinkedIn, TikTok, Bluesky and [22 more networks](/channels) are on the list.
2. In ChatGPT, open **Settings › Security and login** and turn on **Developer mode**.
3. Open [ChatGPT Plugins](https://chatgpt.com/plugins), select the plus button and name the connection PostMovo.
4. Paste the address below, create the connection and look at the tools it finds.
5. Sign in to PostMovo, check what ChatGPT will be able to do, pick the workspace and choose **Allow access**.
6. Start a new chat and add PostMovo from the tools menu.

```text
https://mcp.postmovo.com
```

Check the connection with two requests that change nothing:

```text
List my PostMovo workspaces.
```

```text
Review this week's scheduled posts in the workspace [name]
without changing anything.
```

ChatGPT can show a schedule as an interactive view in the chat, so you see the week and not only a list.

### If it does not connect

| What you see                        | What to do                                                                |
| ----------------------------------- | ------------------------------------------------------------------------- |
| ChatGPT asks for an OAuth client ID | In the advanced OAuth settings enter `ChatGPT` and leave the secret empty |
| Tools are missing or old            | Refresh the connection's metadata and start a new chat                    |
| ChatGPT limits the number of tools  | Use `https://mcp.postmovo.com/code`, a short list with the same functions |
| The connection lost access          | Open it in ChatGPT Plugins and sign in again                              |
| No Developer mode                   | Your plan or your administrator does not allow it                         |

ChatGPT moves its menus from time to time. [The setup guide in our docs](https://postmovo.com/docs/mcp/chatgpt) has the current names.

## Schedule your first post

Do the first one in two steps, so that you see each part work.

```text
Write a short post for my Telegram channel announcing that our
winter sale starts on Monday. Plain tone, no hashtags.
Create it in PostMovo as a draft. Stop after creating the draft.
```

1. Open PostMovo, go to **Publish › Drafts** and read the post.
2. Change it there, or tell ChatGPT what to change.
3. Ask for the time:

```text
Validate that draft. If it passes, schedule it for Monday at 9:00
in my workspace time zone. Tell me the exact time you saved.
```

Now open the calendar in **Publish**. The post stands at its time, labelled as created with ChatGPT.

{{status:instagram,facebook,linkedin}}

[Put your next ChatGPT post on a calendar for free](https://app.postmovo.com/register)

There are two ways to give a time. Name a day and an hour, as above. Or write "add it to the queue": the post then takes the next free posting time of its channel. The second way is less typing once your posting times are set.

## Plan a whole week in one chat

Go step by step. One giant request hides mistakes, four small ones show them.

**1. Find the gaps.**

```text
Look at my PostMovo schedule for the next 14 days. Which channels
have three or more days in a row with nothing planned?
Do not change anything.
```

**2. Write from your material.**

```text
Here are my notes for next week: [paste].
Create one draft per connected channel for Monday, Wednesday and
Friday. Give each channel its own wording and length. Use only facts
from my notes. Keep everything as drafts and list them by channel.
```

**3. Check the set.**

```text
Read these drafts again. Point out any that repeat another, that
mention a date in the past, or that contain a fact I did not give you.
```

**4. Queue what you approved.**

```text
Add drafts 1, 2 and 5 to the queue. Tell me when each will go out.
Leave the others as drafts.
```

A week later, ask which posts did best and why the numbers may be too few to tell. For the writing itself, [20 ChatGPT prompts for social media](/blog/chatgpt-prompts-for-social-media) cover ideas, hooks, replies and analysis.

## Pictures and videos

ChatGPT can open a file picker in the chat. The file goes straight to your PostMovo media library, and ChatGPT attaches it to the draft. A file already in the library works too: "use the newest picture of the shop". For a long video, upload it in PostMovo under **Media library** and tell ChatGPT the file name.

## Habits that prevent mistakes

- **Say draft or schedule in every request.** A draft does nothing until someone schedules it.
- **Name the workspace and the channel.** "My Discord channel" is clearer than "social".
- **Give a full time.** "Tomorrow morning" means something different to a model than to you.
- **Let it validate.** ChatGPT counts characters badly. PostMovo checks them for each network.
- **Paste the facts.** Prices, dates and names come from you, and you check them again in the draft.

## What ChatGPT cannot do here

It cannot connect or reconnect a channel, and it never sees the password of a social account. It posts only to the channels you connected. On YouTube it stops at the draft: you approve every upload in PostMovo, and YouTube's comments and numbers stay there. On [the Free plan](/pricing) each channel holds 10 scheduled posts, so a large batch stops there. Everything it does counts toward the request limit of your plan, which is 150 requests in 15 minutes on Free.

## Frequently asked questions

### Can ChatGPT post to social media automatically?

Yes, when it is connected to a scheduler such as [PostMovo](/agents/chatgpt). ChatGPT creates and schedules the post, and the scheduler publishes it at the set time.

### Does ChatGPT have to stay open for a scheduled post to go out?

No. The post is stored in PostMovo. You can close ChatGPT or delete the chat.

### Is it free?

On the PostMovo side, yes: the connection is part of every plan, and Free covers three channels with 10 scheduled posts each. On the ChatGPT side you need Developer mode and custom connections.

### Can I change or cancel a post ChatGPT scheduled?

Yes. Drag it on the calendar, edit it or delete it in PostMovo, or ask ChatGPT to cancel it.

### Can I do the same with Claude?

Yes, with a custom connector and the same address. [The steps for Claude](/blog/schedule-social-media-posts-with-claude) are a little shorter.
