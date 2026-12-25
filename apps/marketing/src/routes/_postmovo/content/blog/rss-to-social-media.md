You can turn new RSS items into social media posts in four ways: a plugin on your own site, a service such as IFTTT or Zapier, a scheduler that reads feeds, or a workflow in n8n. PostMovo is the way to go if you want each post to sound like you: it shows new feed items ready to turn into posts, and with n8n drafts fill themselves, without posting anything twice.

## Which way fits you

| Way                                                                   | Cost to start                                         | Good for                                                                                        | Watch out for                                                            |
| --------------------------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| [Jetpack Social](https://jetpack.com/social/) (WordPress)             | Free, unlimited shares                                | Your own blog to Facebook, Instagram, Threads, Bluesky, LinkedIn, Mastodon, Nextdoor and Tumblr | Own text per network needs the paid plan                                 |
| [Blog2Social](https://wordpress.org/plugins/blog2social/) (WordPress) | Free version                                          | A long list of networks, also Telegram and Discord                                              | Parts of the automatic posting are paid                                  |
| [IFTTT](https://ifttt.com/plans)                                      | Free, 1,000 credits a month                           | One feed to one network in five minutes                                                         | Little control over the text                                             |
| [Zapier](https://zapier.com/pricing)                                  | Free, 100 tasks a month                               | Feeds that also have to reach other apps                                                        | Each post uses a task. The next plan costs $19.99 a month, billed yearly |
| PostMovo, which we make                                               | {{trial}} days free, then from {{essentials}} a month | Choosing items and writing a text for each network                                              | One click per item; fully automatic only through n8n or the API          |
| [n8n](https://n8n.io/pricing/)                                        | Free on your own server                               | Filters, own texts, approval                                                                    | You build and look after it                                              |

In PostMovo, feeds are part of every plan. If your blog runs on WordPress, [the WordPress ways in detail](/blog/wordpress-auto-post-to-social-media) has the plugins as well.

## Turn feed items into posts in PostMovo

This is the right way for most feeds, because three good links a week beat thirty automatic ones.

1. Open **Create → Feeds** and choose **Add feed**. Paste the feed's address. For most blogs it is the site's address with `/feed`, `/rss` or `/rss.xml` at the end. YouTube channels have one too.
2. New items arrive about every hour. Choose **Save as idea** for one you want to use later, or **Create post** to open it in the composer.
3. Write one sentence of your own about it. If a network needs another text, turn on **Write a different text** in its row.
4. Choose **Queue** under **When to post**. The post takes the channel's next free posting time, so four items from one morning go out at four different times.

[Turn your feed into posts for free](https://app.postmovo.com/register)

LinkedIn, Facebook, Telegram, Bluesky and [most other networks](/channels) take a plain link well. On TikTok or YouTube a feed of articles has nothing to offer.

PostMovo does not post feed items by itself. If you want that, build the workflow below. It puts the items into the same queue.

## Make it automatic with n8n, without double posts

You need an n8n instance and a PostMovo account on any plan. How to install the node and create the key is in [our n8n guide](/blog/automate-social-media-with-n8n), so this starts after that.

### 1. Watch the feed

Add the [RSS Feed Trigger](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.rssfeedreadtrigger/). Enter the feed URL and set Poll Times to every hour. Run it once by hand and look at the field names, since feeds differ. Below we use `guid`, `link`, `title`, `contentSnippet` and `isoDate`.

### 2. Let only fresh items through

Add a Filter node. Keep an item only if its date is within the last two days. This protects you on the day your site moves and 200 old articles look new.

```text
{{ new Date($json.isoDate) > new Date(Date.now() - 2 * 24 * 60 * 60 * 1000) }}
```

### 3. Remember what was posted

Add [Remove Duplicates](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.removeduplicates/) with these settings:

- Operation: Remove Items Processed in Previous Executions
- Keep Items Where: Value Is New
- Value to Dedupe On: the expression below

```text
{{ $json.guid || $json.link }}
```

The node remembers 10,000 values by default. If you read several feeds with several of these nodes, set Scope to Workflow, so that they share one memory.

### 4. Write the text

Add an Edit Fields node and build the post from the fields:

```text
{{ $json.title }}

{{ ($json.contentSnippet || '').slice(0, 140) }}

{{ $json.link }}?utm_source=rss&utm_medium=social
```

The end of the link shows in your statistics what the feed brings. If your links already contain a question mark, start it with `&`. [How to name these parts](/blog/utm-links-for-social-media).

### 5. Create the post as a draft

Add the PostMovo node and choose Post, then Create. Map the workspace, the text and the channels. Then fill the field **Idempotency Key**:

```text
rss-{{ $json.guid || $json.link }}
```

This is the second lock. If you leave the field empty, the node builds a key from the run of the workflow, and a new run can create the post again. With your own key, the same article always means the same request. Keys can have up to 200 characters, so shorten very long links.

Create never publishes. The article is now a draft under **Posts → All posts**, status **Draft**.

### 6. Check, then send

Add Post, then Validate. If it reports a problem, send yourself a message and stop there. For the first two weeks, end the workflow here and queue the drafts by hand. After that you have two ways:

- **The channel's next free time:** call the [queue request](https://postmovo.com/docs/automate/n8n/build-a-workflow) from an HTTP Request node. The key needs the permission **CLI and automation** for this. For feeds this is the better choice, because items never go out all at once.
- **A fixed time:** set the time in the Create step and add Post, then Schedule.

> **Tip:** Test with a copy of the workflow that ends after step 4 and prints the text. Look at ten real items. You will find empty descriptions, HTML leftovers and long titles before your readers do.

## Where double posts come from

Every item in a feed has a title, a link, a date and a **guid**, a fixed ID. Titles get corrected and dates get changed. The guid stays, so it is the thing to compare.

| Cause                                       | What happens                                          |
| ------------------------------------------- | ----------------------------------------------------- |
| You change the date of an old article       | A tool that compares dates takes it for a new one     |
| You run the workflow by hand after an error | The posts that had worked go out again                |
| A request times out and is repeated         | The network or the scheduler gets the same post twice |
| The same article is in two feeds            | It is posted once for each feed                       |
| Your site moves to a new address            | All links change, so all items look new               |

n8n's own trigger shows the first case well. Its [source code](https://github.com/n8n-io/n8n/blob/master/packages/nodes-base/nodes/RssFeedRead/RssFeedReadTrigger.node.ts) compares the date of each item with the latest date it has seen. It does not look at the guid, and an item without a date is never seen. That is why steps 2, 3 and 5 are there.

## Make the posts worth reading

"New blog post:" and a title is the weakest form there is.

1. **Write the social text in your blog.** Many systems let you fill in the excerpt by hand. One sentence there that makes a person curious travels everywhere with the feed.
2. **Change it per channel.** In the composer that is the network's row, in PostMovo's n8n node it is Set Variants. [What to change for each network](/blog/cross-post-without-sounding-like-a-robot).
3. **Leave space.** Two hours or more between posts on one channel. Set the posting times once and the queue keeps the distance.
4. **Name the source.** If the feed is not yours, add a sentence of your own, and do not copy the full text or the picture. Both belong to someone else.

The API takes [450 requests in 15 minutes](https://postmovo.com/docs/automate/rate-limits) on the smallest plan. That is plenty for a blog, and too little for a loop over an old archive.

## Frequently asked questions

### Can I post an RSS feed to social media for free?

Yes. IFTTT has a free plan with 1,000 credits a month, Jetpack Social is free for WordPress, and n8n is free on your own server. PostMovo has feeds, the API and the n8n node in every plan, free for the first {{trial}} days.

### How do I stop RSS automation from posting twice?

Compare the guid and not the date, keep a memory of what was posted, and send an idempotency key with each post. The n8n example above does all three.

### Can I post an RSS feed to Instagram automatically?

Some tools can, such as Jetpack Social or Blog2Social. Each item needs a picture, and a post that lives from its link has a hard time there. A picture with one idea from the article works better.

### How often does an RSS trigger check for new items?

In n8n you choose it in the trigger. PostMovo looks about every hour. In Zapier and IFTTT it depends on your plan, and paid plans check more often.

### Does automated RSS posting hurt my reach?

Posting at a set time is not the problem. A stream of bare links that nobody reacts to is. [What is known about automation and reach](/blog/social-media-automation).
