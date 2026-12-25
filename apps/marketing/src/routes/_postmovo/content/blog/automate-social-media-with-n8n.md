To automate social media with n8n, start a workflow with a trigger such as an RSS feed or a new spreadsheet row, and end it with a node that puts the post on your social calendar. The PostMovo node does that last part: it creates a draft for each channel, checks it and schedules it. It works on every plan, and one key serves every network you connect.

## What to build, and what not

| Trigger                             | What comes out                                        | Needs a person                          |
| ----------------------------------- | ----------------------------------------------------- | --------------------------------------- |
| New article in your feed            | A draft per channel with title, one sentence and link | Reads it before it goes out             |
| New release                         | An announcement                                       | Yes, at least at first                  |
| Row marked "ready" in a sheet       | A scheduled post                                      | No, someone marked the row              |
| Fixed day, such as a community call | A reminder                                            | No                                      |
| Comment, complaint, outage          | Nothing                                               | [Always](/blog/social-media-automation) |

If you only want to turn articles from a feed into posts now and then, you do not need n8n: **Create → Feeds** in PostMovo shows new stories within about an hour, and **Create post** opens the composer.

## Install the node and add a key

You need your own n8n server where you may install community nodes. On n8n Cloud, use n8n's HTTP Request node [as in the docs](https://postmovo.com/docs/automate/n8n#without-the-node): Cloud installs only nodes that n8n has reviewed, and the review of ours is not done yet.

1. Sign up for PostMovo and connect a channel with **New connection** on the **Connections** page. Discord, Telegram, Bluesky, Mastodon, YouTube and [others](/channels) are open.
2. Start n8n 3.0 or later with `N8N_UNVERIFIED_PACKAGES_ENABLED=true`, or it refuses the package. Then open **Settings › Community nodes**, select **Install** and enter the package name below.
3. In PostMovo, open **API keys** and choose **Create key**. Name it after the workflow, take **Read and write**, leave **Access to all workspaces** off and choose **Create key**.
4. In n8n, add a **PostMovo API** credential. The **Base URL** is `https://api.postmovo.com`. Paste the key into **API Token**.
5. Add the node, choose **Workspace › Get Many** and run it. The output lists the workspace, and nothing has changed.

```text
@postmovo/n8n-nodes-postmovo
```

## First workflow: every new article becomes a draft

This one is useful on the first day and cannot embarrass you, because it stops at a draft.

1. **RSS Feed Trigger** watches your blog's feed.
2. **Edit Fields** builds the text from title, description and link.
3. **PostMovo: Post › Create** saves the post for your channels.

The text for step 2:

```text
{{ $json.title }}

{{ ($json.contentSnippet || '').slice(0, 140) }}

{{ $json.link }}
```

In step 3, map these fields:

| Field           | Value                                               |
| --------------- | --------------------------------------------------- |
| Workspace       | Your workspace ID from the test run                 |
| Title           | The article title. It is internal and not published |
| Content profile | `short_text`, or `link_share` for a link            |
| Source text     | The text from step 2                                |
| Accounts        | The IDs from **Account › Get Many**                 |

Put this into the node's **Idempotency Key** field. It stops the same article from arriving twice:

```text
rss-{{ $json.guid || $json.link }}
```

Run it once, then open **Posts → All posts** in PostMovo and filter by the status **Draft**. To change the wording for one channel, choose **Edit** and turn on **Write a different text** in its row. **Add to Queue** puts the draft in the queue.

[Send your first draft from n8n for free](https://app.postmovo.com/register)

## Let it schedule by itself

After a few weeks of drafts that needed no edits, add three more nodes.

1. **Post › Validate** with the new post's ID. If it returns issues, send yourself a message and stop.
2. **Post › Schedule**, with the revision from the latest result. It uses the `scheduled_at` you set in Create or Update, a time with an offset such as `2027-01-12T09:00:00+01:00`.
3. **Post › Get** after that time, to read the result for each channel.

The node schedules for an exact time. To use the channel's next free posting time instead, call the queue request from n8n's HTTP Request node. The request needs a key with the permission **CLI and automation**:

```text
POST https://api.postmovo.com/v1/publications/{id}/queue
{"expected_revision": 1}
```

For feeds the queue is the better choice. Four articles on one morning then take four different times.

One network keeps you in the loop. YouTube wants a person to approve every upload, so a video your workflow schedules there waits until you approve it in PostMovo. The post's other channels go out on time.

## Give each channel its own text

Add **Post › Set Variants** after Create, with one variant per channel. It replaces the saved ones, so include every channel you want to keep. A Discord post can be longer and more relaxed than one on Bluesky, which stops at 300 characters.

For a picture or a video, use **Media › Upload Binary** when an earlier node returns a file. Name the binary property, usually `data`, add alt text, and map the returned media ID into the post.

If you want a model to rewrite the text, put your own AI node before Create. PostMovo stores, checks and publishes what arrives. It does not write.

## Make it safe to run twice

A node fails, you fix it and press Execute again. Without care, the same post is created twice.

Every action that changes something sends an idempotency key. If you leave the field empty, the node builds a key from the n8n execution ID, so retries inside one run are safe, but a new run gets a new key. That is why the example uses the article's `guid`: the same article always maps to the same request. [RSS without double posts](/blog/rss-to-social-media) adds a filter and a memory for old items.

Two more things to know:

- The node retries up to three times when no answer arrives, and on `429`, `502`, `503` and `504`.
- A revision conflict is not retried. Someone edited the post in PostMovo after your workflow read it. Read it again, then decide.

## When a post fails

One channel can fail while the others publish. Look in this order:

1. **Post › Get** shows each channel's status and error.
2. **Post › Get Events** shows the network's own message and the attempts.
3. Fix the cause and run **Post › Retry Failed Variants**. It repeats only what failed.

To hear about it without looking, add n8n's Webhook node and register its production address in PostMovo on the **Webhooks** page with the event `post.failed`.

A `402` is no error in your workflow. It is about your plan: none has been chosen yet, or one of its limits is reached, and the message says which. Requests are limited as well ([the numbers](https://postmovo.com/docs/automate/rate-limits)), so put a Wait node into a loop over many items.

## Frequently asked questions

### Can n8n post to social media?

Yes. It can call single networks with their own nodes, or a scheduler that covers several. With the PostMovo node, one workflow serves all your connected channels.

### Is there a PostMovo trigger for n8n?

No, the node has actions only. Start with a Schedule Trigger, an RSS or spreadsheet trigger, or a Webhook node that receives PostMovo's events.

### Can I automate social media with n8n for free?

n8n itself can run on your own server at no charge. PostMovo is free for the first {{trial}} days, API key included, and costs from {{essentials}} a month after that.

### Can a person approve posts from a workflow?

Yes. End the workflow with Create, and each post waits as a draft. On the Team plan, [approvals](/features/collaborate) add an approver who has to say yes first.

### Do I need n8n to automate PostMovo?

No. Use [the REST API](/blog/social-media-api-schedule-posts-with-one-request) from your own code, or [an AI assistant](/blog/schedule-social-media-posts-with-claude) if the job needs judgment.
