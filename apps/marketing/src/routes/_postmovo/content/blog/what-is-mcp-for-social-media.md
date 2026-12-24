An MCP server is a service that lets an AI assistant such as ChatGPT or Claude use another product for you. For social media, that means the assistant can see your calendar, save drafts and schedule posts, instead of only writing text you copy out. PostMovo has one on every plan, and connecting it takes an address and a sign-in, no code.

## MCP in plain words

MCP stands for Model Context Protocol. It is an open standard, introduced by Anthropic in 2024, for how an assistant talks to tools outside the chat window. Before it, every assistant needed its own plug-in for every app. Now an app describes once what it can do, and any assistant that speaks the protocol can use it.

Four words come up in every explanation:

| Word   | What it is                                          | Example                     |
| ------ | --------------------------------------------------- | --------------------------- |
| Client | The assistant you talk to                           | ChatGPT, Claude, Cursor     |
| Server | The service of the product the assistant should use | `https://mcp.postmovo.com`  |
| Tool   | One action the server offers                        | `list_posts`, `create_post` |
| Scope  | How much the client may do                          | Read-only or full access    |

A remote server is an address on the internet: you paste it and sign in. A local server is a small program on your own computer, mostly for developers. For social media work the remote kind is the easy path.

## What happens when you ask for something

You never see the protocol. You write one sentence:

```text
Put my launch draft in the queue and tell me when it goes out.
```

Behind it, the assistant picks tools from PostMovo's list, one after the other:

| Step | Tool                | What comes back                            |
| ---- | ------------------- | ------------------------------------------ |
| 1    | `list_workspaces`   | Which workspace is yours                   |
| 2    | `list_posts`        | The draft called "Launch"                  |
| 3    | `validate_post`     | Whether it fits the limits of each network |
| 4    | `add_post_to_queue` | The next free posting time of each channel |

Then it answers in a sentence, for example: Tuesday at 9:00 on Bluesky, 17:00 on Telegram. The assistant did the reading and choosing. PostMovo did the checking and will do the publishing, whether the chat is open or not.

## Try it with your own calendar

1. Sign up for PostMovo and connect one channel with **+** beside **Channels**. Instagram, LinkedIn, Facebook, TikTok, Bluesky and [22 more networks](/channels) are on the list.
2. Copy the address below. It is also under **Settings › Integrations**, with a copy button.
3. Add it to your assistant as a custom connector or MCP server.
4. Sign in to PostMovo. The page lists what the assistant will and will not be able to do. Pick the workspace and choose **Allow access**.
5. Ask for something that changes nothing: "Show me everything scheduled this week."

```text
https://mcp.postmovo.com
```

Where the address goes depends on the assistant:

| Assistant                                      | Where                                                   | Full walkthrough                                                              |
| ---------------------------------------------- | ------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Claude                                         | **Customize › Connectors › Add custom connector**       | [Schedule posts with Claude](/blog/schedule-social-media-posts-with-claude)   |
| ChatGPT                                        | Developer mode, then the plus button in ChatGPT Plugins | [Schedule posts with ChatGPT](/blog/schedule-social-media-posts-with-chatgpt) |
| Claude Code                                    | One command in the terminal                             | [Posts from your terminal](/blog/post-from-the-terminal-with-claude-code)     |
| Cursor, Codex, Gemini CLI, Perplexity and more | A settings page or a few lines of configuration         | [Setup for each assistant](/agents)                                           |

When the first answer is right, ask for a first draft:

```text
Here are my notes from this week: [paste]. Create one draft with a
version for each connected channel. Stop after creating the draft.
```

You find it in **Publish › Drafts**. It does nothing until you or a later request schedules it.

{{status:instagram,linkedin}}

[Connect your assistant to a real calendar for free](https://app.postmovo.com/register)

## What it can and cannot do

| With full access it can                           | It cannot                                         |
| ------------------------------------------------- | ------------------------------------------------- |
| Read channels, posts, queue, comments and results | See the passwords or keys of your social accounts |
| Save drafts and ideas, upload media               | Connect or remove channels                        |
| Schedule, queue, publish and delete posts         | Post to a network you have not connected          |
| Reply to and hide comments                        | Reach a workspace you did not allow               |

YouTube is the exception to the left column. There an assistant prepares drafts, you approve every upload in PostMovo, and YouTube's comments and numbers stay with you.

A read-only connection does the first line and changes nothing. The assistant asks for one of the two levels when you connect, and the sign-in page shows which one you are about to allow.

## MCP, an API or an automation tool

|                                                               | Made for    | Use it when                                                                 |
| ------------------------------------------------------------- | ----------- | --------------------------------------------------------------------------- |
| MCP                                                           | Assistants  | The job needs reading and judgment, like turning an article into four posts |
| [API](/blog/social-media-api-schedule-posts-with-one-request) | Programs    | Your own app or script sends exact requests                                 |
| [n8n or a similar tool](/blog/automate-social-media-with-n8n) | Fixed flows | The job is the same every time                                              |

They can share one account. A workflow may create the drafts, and an assistant may tidy them up on Friday.

## Five checks before you connect any MCP server

1. **Take the address from the product's own site.** Never from a forum post or a list you cannot trace.
2. **Read the access page.** If it asks for more than the job needs, stop.
3. **Allow one workspace,** not all of them.
4. **Ask for drafts** until you trust the results, and check every price, date and name.
5. **Be careful with text written by strangers.** A comment can contain a sentence meant for your assistant. Let it sort comments and suggest replies, and send them yourself.

To end the connection in PostMovo, open **Settings › Integrations** and choose **Disconnect**. The posts it created stay.

## Do you need it?

Not to schedule posts. If you like writing in the composer and dragging posts on a calendar, keep doing that. MCP pays off when you already work with an assistant every day, when you turn long texts into posts for several networks, or when you want last week's numbers in three sentences.

Schedulers are only one kind. Analytics, ads and design tools have servers too: [the official MCP servers for marketing](/blog/mcp-servers-for-marketing).

## Frequently asked questions

### What does MCP stand for?

Model Context Protocol. It is an open standard that lets AI assistants use other apps and services.

### Is MCP only for developers?

No. A remote server needs an address and a sign-in. ChatGPT and Claude have a settings page for it.

### Is it safe to give an AI assistant access to my social accounts?

The assistant gets access to your scheduler, not to the accounts themselves. It never sees their passwords, and you can disconnect it at any time. Ask for drafts and read them before they go out.

### Does PostMovo's MCP server cost extra?

No. It is part of every plan, and the Free plan covers three channels with 10 scheduled posts each. You pay for the assistant only if its own plan costs something.

### Can the assistant publish without asking me?

With full access it can publish when your request says so. Creating a post never publishes it, and many assistants ask before they use a tool.
