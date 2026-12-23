You can turn new RSS items into social media posts in four ways: a plugin on your own site, a service such as IFTTT or Zapier, a scheduler that reads feeds, or a workflow in n8n. A plugin is best for your own WordPress blog. n8n is best when you want to check, change or approve the text first.

The hard part is never the first post. It is making sure that nothing goes out twice, and that ten items at once do not become ten posts at once. This guide compares the four ways and then builds an n8n workflow that solves both.

## Which way fits you

| Way                                                                   | Cost to start               | Good for                                                                                        | Watch out for                                                            |
| --------------------------------------------------------------------- | --------------------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| [Jetpack Social](https://jetpack.com/social/) (WordPress)             | Free, unlimited shares      | Your own blog to Facebook, Instagram, Threads, Bluesky, LinkedIn, Mastodon, Nextdoor and Tumblr | Own text per network needs the paid plan                                 |
| [Blog2Social](https://wordpress.org/plugins/blog2social/) (WordPress) | Free version                | A long list of networks, also Telegram and Discord                                              | Parts of the automatic posting are paid                                  |
| [IFTTT](https://ifttt.com/plans)                                      | Free, 1,000 credits a month | One feed to one network in five minutes                                                         | Little control over the text                                             |
| [Zapier](https://zapier.com/pricing)                                  | Free, 100 tasks a month     | Feeds that also have to reach other apps                                                        | Each post uses a task. The next plan costs $19.99 a month, billed yearly |
| Scheduler with RSS                                                    | From a few dollars          | Feeds next to your normal posts                                                                 | Not every plan has it                                                    |
| [n8n](https://n8n.io/pricing/)                                        | Free on your own server     | Filters, own texts, approval                                                                    | You build and look after it                                              |

Schedulers that read feeds: [Postiz](https://postiz.com/pricing) on every plan, [Publer](https://publer.com/plans) from Professional, [SocialPilot](https://www.socialpilot.co/pricing) with ten feeds on its first plan, and [SocialBee](https://socialbee.com/pricing/). PostMovo, which we make, shows new items under [Create](/features/create) › Feeds within about an hour, and one click turns an item into a draft. It does not post them by itself. For that you use its API or its n8n node, as shown below.

If your site runs on WordPress, a plugin does not even need the feed. [The WordPress ways in detail](/blog/wordpress-auto-post-to-social-media).

## What a feed gives you

An RSS feed is a list of your latest items in a form that programs can read. For most blogs you find it by adding `/feed`, `/rss` or `/rss.xml` to the address. Four fields matter:

- **title** and a short **description**, which become your text
- **link**, which people should click
- **date**, which most tools use to see what is new
- **guid**, a fixed ID for the item, often the same as the link

The guid is the hero of this story. Titles get corrected and dates get changed. The guid stays, so it is the thing to compare.

## Where double posts come from

| Cause                                       | What happens                                          |
| ------------------------------------------- | ----------------------------------------------------- |
| You change the date of an old article       | A tool that compares dates takes it for a new one     |
| You run the workflow by hand after an error | The posts that had worked go out again                |
| A request times out and is repeated         | The network or the scheduler gets the same post twice |
| The same article is in two feeds            | It is posted once for each feed                       |
| Your site moves to a new address            | All links change, so all items look new               |

n8n's own trigger shows the first case well. Its [source code](https://github.com/n8n-io/n8n/blob/master/packages/nodes-base/nodes/RssFeedRead/RssFeedReadTrigger.node.ts) compares the date of each item with the latest date it has seen. It does not look at the guid, and an item without a date is never seen. That is fine for most blogs, but you should add your own check.

## Build it in n8n, without double posts

You need an n8n instance and an account in a scheduler. We use PostMovo here, on any plan. How to install its node and create the key is in [our n8n guide](/blog/automate-social-media-with-n8n), so this example starts after that.

### 1. Watch the feed

Add the [RSS Feed Trigger](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.rssfeedreadtrigger/). Enter the feed URL and set Poll Times to every hour. Run it once by hand: it returns the newest item. Look at the field names, since feeds differ. Below we use `guid`, `link`, `title`, `contentSnippet` and `isoDate`.

### 2. Let only fresh items through

Add a Filter node. Keep an item only if its date is within the last two days:

```text
{{ new Date($json.isoDate) > new Date(Date.now() - 2 * 24 * 60 * 60 * 1000) }}
```

This protects you on the day your site moves and 200 old articles look new.

### 3. Remember what was posted

Add [Remove Duplicates](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.removeduplicates/) with these settings:

- Operation: Remove Items Processed in Previous Executions
- Keep Items Where: Value Is New
- Value to Dedupe On: the expression below

```text
{{ $json.guid || $json.link }}
```

The node remembers 10,000 values by default. That is more than enough for a blog. If you read several feeds with several of these nodes, set Scope to Workflow, so that they share one memory.

### 4. Write the text

Add an Edit Fields node and build the post from the fields. Keep the pattern simple:

```text
{{ $json.title }}

{{ ($json.contentSnippet || '').slice(0, 140) }}

{{ $json.link }}?utm_source=rss&utm_medium=social
```

The end of the link lets you see in your statistics what the feed brings. If your links already contain a question mark, start it with `&`. [How to name these parts](/blog/utm-links-for-social-media).

### 5. Create the post as a draft

Add the PostMovo node and choose Post, then Create. Map the workspace, the text and the channels. Then fill the field **Idempotency Key**:

```text
rss-{{ $json.guid || $json.link }}
```

This is the second lock. If you leave the field empty, the node builds a key from the run of the workflow, and a new run can create the post again. With your own key, the same article always means the same request. Keys can have up to 200 characters, so shorten very long links.

Create never publishes. The article is now a draft you can open and change.

### 6. Check, then send

Add Post, then Validate. If it reports a problem, send yourself a message and stop there.

For the first two weeks, end the workflow here and approve the drafts by hand. After that you have two ways:

- **A fixed time:** set the time in the Create step and add Post, then Schedule.
- **The channel's next free slot:** call the [queue request](https://postmovo.com/docs/automate/n8n/build-a-workflow) from an HTTP Request node. The key needs the access level "CLI and automation" for this.

The queue is the better choice for feeds. If four articles appear on one morning, they take four different slots.

> **Tip:** Test with a copy of the workflow that ends after step 4 and prints the text. Look at ten real items. You will find empty descriptions, HTML leftovers and titles that are too long before your readers do.

## How many posts are too many

A feed does not know your audience. Set limits yourself.

- **Post your own feed in full, other feeds in part.** Three good links a week are better than thirty.
- **Leave space.** Two hours or more between posts on one channel.
- **Mind the plan.** PostMovo Free holds ten waiting posts per channel. The API of the Free plan takes [150 requests in 15 minutes](https://postmovo.com/docs/automate/rate-limits), which is plenty for a blog, but not for a loop over an old archive.
- **Choose the right networks.** Telegram and Discord readers expect plain links. On TikTok or YouTube a feed has nothing to offer.

## Make the posts worth reading

"New blog post:" and a title is the weakest form there is. Three changes help more than any tool.

1. **Write the social text in your blog.** Many systems let you fill in the excerpt by hand. Write one sentence for it that makes a person curious, and the feed carries it everywhere.
2. **Change it per channel.** In PostMovo's node, Set Variants gives each channel its own text. [What to change for each network](/blog/cross-post-without-sounding-like-a-robot).
3. **Come back later with one idea from the article.** Do that by hand. A single number or tip often does better than the link itself.

If the feed is not yours, name the source, add a sentence of your own, and do not copy the full text or the picture. Both belong to someone else.

## Frequently asked questions

### Can I post an RSS feed to social media for free?

Yes. IFTTT has a free plan with 1,000 credits a month, Jetpack Social is free for WordPress, and n8n is free on your own server. PostMovo's free plan includes the API and the n8n node for three channels.

### How do I stop RSS automation from posting twice?

Compare the guid and not the date, keep a memory of what was posted, and send an idempotency key with each post. The n8n example above does all three.

### Can I post an RSS feed to Instagram automatically?

Some tools can, such as Jetpack Social or Blog2Social. Each item needs a picture, and a post that lives from its link has a hard time there. A picture with one idea from the article works better.

### How often does an RSS trigger check for new items?

In n8n you choose it in the trigger. In Zapier and IFTTT it depends on your plan, and paid plans check more often.

### Does automated RSS posting hurt my reach?

Posting at a set time is not the problem. A stream of bare links that nobody reacts to is. [What is known about automation and reach](/blog/social-media-automation).
