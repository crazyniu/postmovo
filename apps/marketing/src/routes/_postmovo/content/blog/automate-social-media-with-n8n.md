If you already run n8n, your workflows know when something worth posting happens: a new article in your feed, a release, a new row in a spreadsheet. What they usually cannot do is put a post on your social calendar. This guide adds that last step. You will install a node, build a workflow that drafts, checks and schedules a post, and make it safe to run twice.

## What is worth automating, and what is not

n8n is good at jobs that are the same every time. For social media, these fit well:

- A new blog article becomes a draft for each channel.
- A new release or changelog entry becomes an announcement.
- A row in a planning spreadsheet becomes a scheduled post.
- A weekly reminder, such as a community call, goes out without anyone remembering it.
- A file dropped into a folder becomes a post with that picture attached.

Some jobs should stay with a person: answering comments, anything about an outage or a price change, and the final yes on posts that carry claims. The workflow in this guide stops at a draft first for that reason.

## What you need

- An n8n instance where you may install community nodes, running Node.js 22.22 or newer.
- A PostMovo account with at least one connected channel.
- A PostMovo API key. The API is part of every plan, including Free.

> **Tip:** YouTube, Discord, Bluesky, Mastodon and [more networks](/channels) can be connected in PostMovo today. The other networks open as each one approves the PostMovo app. A workflow built now keeps working when you connect more channels later.

## Install the node and add your key

The node is a community package. Inside n8n it is labelled OpenPost, which is the name the package carries. With the PostMovo address in its credential, it works with your PostMovo account.

1. In n8n, open Settings, then Community nodes, select Install and enter the package name shown below.
2. In PostMovo, open Settings, then API, and choose New key. Pick "REST API read and change", limit the key to this workspace only, and name it after the workflow so you can revoke it later.
3. In n8n, add an "OpenPost API" credential. Set Base URL to `https://app.postmovo.com`, with no `/api` at the end. Paste the key into API Token.
4. Run a test that changes nothing. The package ships a `list-workspaces` example workflow. Import it, select your credential and run it. The output lists the workspaces your key can open.

```text
@getopenpost/n8n-nodes-openpost
```

The node covers these resources: Workspace, Account, Post, Posting Schedule, Media, Social Set and Job. It has no trigger of its own, so a workflow starts from one of n8n's triggers.

## Build the workflow

The pattern below is the same whatever starts it. Create, Schedule and Publish Now are separate actions in the node, so creating a post never publishes it as a side effect.

1. Start with a trigger. Use Schedule Trigger for a recurring post, Webhook for an event from another system, or a feed or spreadsheet trigger for new content. Keep one intended post per item.
2. Create a draft. Add the node and choose Post, then Create. Map the workspace, an internal title, the content profile, the source text and the accounts from the incoming item. For a plain text post the content profile is `short_text`.
3. Run it once and look. Open PostMovo, go to Publish and find the draft under Drafts. Check the channels, the text and the settings before you build further.
4. Validate. Add Post, then Validate, with the new post's ID. If it returns issues, stop the workflow or send the item somewhere a person will see it.
5. Pick a time. To use the channel's own posting times, add Posting Schedule, then Get Next Available Slot, and write that time into the post with Post, then Update.
6. Schedule. Add Post, then Schedule, and pass the revision from the latest result. To send at once, use Post, then Publish Now.
7. Check the result. When the action returns a job ID, use Job, then Get, until the job finishes. Then Post, then Get, shows each channel's outcome.

The package also ships a `create-draft` example that covers the first two steps. Replace its placeholder workspace ID before you run it.

## Example: every new article becomes a set of drafts

Here is a first workflow that is useful and cannot embarrass you.

1. An RSS trigger watches your blog's feed.
2. A Set node builds the text: the article title, one line from the description, and the link.
3. The node creates a post with Post, then Create, for your Discord and Telegram channels.
4. The workflow ends there. No schedule step.

Each new article now shows up in PostMovo as a draft. You open it, adjust the wording for each channel in the composer, and [schedule it or add it to the queue](/features/publish). After a few weeks of drafts that need no edits, add the Validate and Schedule steps.

If you put a model in the middle to rewrite the text, that is your own n8n node and your own model. PostMovo stores, schedules and publishes what the workflow sends. It does not write the post.

## Make it safe to run twice

Workflows get rerun: a node fails, you fix it, you press Execute again. Without care, that creates the same post twice.

Every write action in the node sends an idempotency key, which tells PostMovo "this is the same request as before". If you leave the Idempotency Key field empty, the node builds one from the n8n execution ID, the action and the item's position. That covers retries inside one execution. A fresh execution gets new keys and can create the post again.

The fix is to set your own key from something that identifies the content, such as the article's URL or the row ID from your sheet. The same input then maps to one post, however often the workflow runs. Reuse a key only for the same action with the same input. A different payload under a used key returns a conflict.

Two more behaviours to know:

- The node retries up to three attempts when no response arrives, and on `429`, `502`, `503` and `504`.
- A revision conflict is not retried. It means someone edited the post in PostMovo after your workflow read it. Read the post again, then decide whether to keep their change or stop for review.

## When a post fails

One channel can fail while the others publish. Trace it in this order.

1. Job, then Get, if the action returned a job ID.
2. Post, then Get, to see each channel's status and error.
3. Post, then Get Events, for the network's own error and the attempt history.
4. Fix the cause, then run Post, then Retry Failed Variants. It retries only the channels that failed.

Errors include a request ID when the server returns one. Store it with the n8n execution ID. Never log the key itself.

## Attach a picture or a video

When an earlier node returns a file as binary data, add Media, then Upload Binary. Select the workspace, give the name of the binary property that holds the file, such as `data`, and add alt text. The node returns a media ID. Map that ID into the post's media field.

If PostMovo already holds the identical file, the node returns the existing item and uploads nothing. Media, then Get Many, lets you pick something already in your library.

## Mistakes to avoid

- Publishing from the first version of a workflow. Start with drafts.
- One key for everything. Give each workflow its own key, bound to one workspace, so you can revoke one without breaking the rest.
- Turning on continue-on-fail without handling the error items. Later nodes then schedule posts that were never validated.
- The same text for every channel. Map different text per channel, or edit the drafts by hand.
- Forgetting the plan limit. On the Free plan a channel holds up to 10 scheduled posts. [Paid plans](/pricing) remove that limit.

## Frequently asked questions

### Is there a PostMovo trigger node for n8n?

No. The node has actions only. Start a workflow with n8n's Schedule Trigger, Webhook or another trigger, and use the node for the steps that create and schedule posts.

### Why is the node called OpenPost in n8n?

That is the name the community package carries, and n8n shows the package's own labels. Set the credential's Base URL to `https://app.postmovo.com` and it talks to your PostMovo account.

### Can a workflow publish without anyone looking?

Only if you build it that way. Create makes a draft and nothing more. A post goes out only after a Schedule or Publish Now step, so leaving those out keeps a person in the loop. On the Team plan, [approvals](/features/collaborate) add a formal review step for people.

### Do I need n8n to automate PostMovo?

No. The same actions are available over [the REST API](/blog/social-media-api-schedule-posts-with-one-request) for your own code, and over the MCP server for an AI assistant. n8n fits when you want a visual flow that joins several tools.

### Where are the full instructions?

In [the n8n guide in the docs](https://postmovo.com/docs/automate/n8n), which also covers building a publishing workflow and handling retries.
