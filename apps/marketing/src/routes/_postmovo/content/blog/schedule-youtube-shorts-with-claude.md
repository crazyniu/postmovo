Writing a title and description for every Short is small work that adds up. If you already shot and edited a week of clips, Claude can do the writing and the scheduling while you keep the final say. This guide [connects Claude to PostMovo](/agents/claude), has it prepare a week of Shorts as drafts, and walks through the review that comes before anything goes live.

## What you need

- A PostMovo account with your [YouTube channel](/channels/youtube) connected. [The Free plan](/pricing) is enough to follow along.
- A Claude account on the web, desktop or phone.
- The Shorts themselves, already edited and exported as vertical video files.

## Connect Claude once

PostMovo [speaks MCP](/mcp), the protocol Claude uses to work with other apps. You add it as a custom connector one time, and it stays available in every conversation.

1. In Claude, open Customize › Connectors and choose Add custom connector.
2. Name it PostMovo and paste the URL below. Leave the client ID and secret empty.
3. Sign in to PostMovo in the browser window that opens, pick a workspace and choose read-only or full access.

```text
https://app.postmovo.com/mcp
```

Read-only access lets Claude look at your channels, schedule and numbers. Full access also lets it create drafts and schedule posts. For this guide you need full access. To check the connection, start a new chat and ask:

```text
List my PostMovo workspaces.
```

If Claude answers with your workspace name, you are ready.

Next, put the clips where Claude can find them: upload the week’s Shorts to your PostMovo media library. Give each file a name that says what it shows, such as “pricing-mistake.mp4” or “desk-setup-tour.mp4”. Claude reads those names, so clear names lead to better titles and fewer mix-ups.

## Ask for drafts, not posts

The safest first habit is to have Claude create drafts. A draft does nothing until you schedule it, so a weak title or a wrong clip costs you nothing. Give Claude the context it cannot guess: who the channel is for, how you write, and when you want things to go out.

```text
Look at the videos in my PostMovo media library named for this week.
For each one, create a YouTube Short draft on my YouTube channel:
- a title under 60 characters that says what the viewer learns
- a two-sentence description in plain language, no hashtag walls
- privacy set to public and the Shorts setting turned on
Plan one Short per day from Monday to Friday at 5 pm my time,
but leave them as drafts. Do not schedule or publish anything.
When you are done, list each draft with its title and planned day.
```

Claude will work through the clips and report back. In PostMovo, the drafts show up in the Drafts tab of the Publish page, each with its own YouTube title, description, privacy and Shorts settings.

## Review, then schedule

Open each draft before it goes anywhere. This takes a few minutes and is the part you should never skip. Check:

- The video matches the title. File names can be ambiguous.
- The title sounds like you and makes a promise the clip keeps.
- Nothing in the description is made up, such as a product claim or a date.
- Privacy and the Shorts setting are what you expect.

Fix anything by hand in the composer, or tell Claude what to change and let it edit the draft. When a draft looks right, schedule it yourself, or tell Claude that the week is approved and ask it to schedule the drafts for the planned times. Either way, the posts then appear on the calendar, where you can drag one to a new time if the week changes.

> **Tip:** If you want Claude to only plan and never schedule, connect it with read-only access and keep a second, full-access connection for the days you are ready to hand over more.

## Make it a weekly habit

Once the first week works, the routine is short: export the clips, upload them, send Claude the same prompt, and review. After a few weeks, ask Claude to read your Insights first and tell you which titles got the most views, then use that when it writes the next batch. You stay the editor; Claude does the typing.
