If you build in public, the best material for your posts is already in your repository: the changelog, the commit history, the pull request you merged an hour ago. [Claude Code](/agents/claude-code) can read all of that. Connect it to PostMovo and it can also turn what it reads into drafts and scheduled posts, without you opening a browser.

## Add PostMovo to Claude Code

Run one command:

```sh
claude mcp add --transport http --scope user postmovo https://app.postmovo.com/mcp
```

User scope makes PostMovo available in every project, so you set it up once. Then start Claude Code, run /mcp, and sign in to PostMovo in the browser tab that opens. You will be asked to pick a workspace and choose read-only or full access. Choose full access if you want Claude Code to create drafts.

Check that it works:

```text
List my PostMovo workspaces and connected channels.
```

## From a changelog to drafts

A changelog is written for people who already use your product. A post is for people who might. Ask Claude Code to do the translation and to stay close to the facts in the file.

```text
Read the newest section of CHANGELOG.md.
Pick the one or two changes a user would care about most.
For each, create a PostMovo draft for every connected channel:
say what changed and why it helps, in plain words, without
version numbers or internal names. Do not invent features that
are not in the changelog. Leave everything as drafts.
```

Claude Code reads the file locally, writes the drafts, and creates them in PostMovo through [the MCP connection](/mcp). Each channel gets its own version, so a short [Telegram](/channels/telegram) announcement and a fuller [Discord](/channels/discord) post can say the same thing in different ways.

## From a merged pull request

For smaller updates, the pull request is often the best source. If you use the GitHub CLI, Claude Code can read the description and the diff before it writes.

```text
Use gh to read pull request 214: title, description and changed files.
If it changes something a user would notice, draft one short post
about it for my Discord channel and schedule it for the next open
posting time. If it is internal only, tell me and do nothing.
```

Notice the last line. Giving the agent permission to do nothing is useful. Not every merge deserves a post, and an agent that is told to always post will always find something to say.

## Review before it goes out

Even when the source is your own code, read what the agent wrote. Look for these:

- Claims the code does not support, such as “faster” when nothing was measured.
- Internal names, branch names or ticket numbers that mean nothing to users.
- A feature described as available when it is still behind a flag.
- The right channel. A note for your Discord members may not suit a public channel.

You can review from the terminal by asking Claude Code to list the drafts it created, or open the Publish page and read them in the Drafts tab. Scheduled posts appear on [the calendar](/features/publish), where you can drag a post to a different time in 15-minute steps.

> **Tip:** Keep the agent on drafts until you have reviewed a few rounds and trust its judgment on your codebase. Even then, read every post before it goes live.

## When you want it fully scripted

Claude Code is the easy start because you can talk to it. If you would rather wire posting into a release script or CI job, PostMovo also has a REST API, a TypeScript SDK, a CLI and an n8n node, all using API keys you create in the app. Webhooks can tell your own systems when something happens, for example when a channel disconnects. The same rule applies there: have the script create drafts, and let a person approve them.
