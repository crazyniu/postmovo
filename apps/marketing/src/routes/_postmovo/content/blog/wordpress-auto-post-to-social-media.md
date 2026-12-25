You can auto-post from WordPress to social media in two ways: with a plugin that sends a title and a link the moment you publish, or with a scheduler that turns each article into posts with their own text and time. PostMovo does the second: it reads your blog's feed, opens a new article as a draft, and can publish to WordPress itself.

## Four ways at a glance

Prices are from December 2026.

| Way                         | What it does                                                    | Cost                                                  | What to check                          |
| --------------------------- | --------------------------------------------------------------- | ----------------------------------------------------- | -------------------------------------- |
| PostMovo                    | Several posts from one article, each with its own text and time | {{trial}} days free, then from {{essentials}} a month | You read each post before it goes out  |
| Jetpack Social              | One post at the moment of publishing                            | Free, or $9.95 a month                                | No X. Own text per network costs extra |
| Other plugins               | The same with other networks                                    | From $0 to about $29 a month                          | More settings on your site             |
| Automation service with RSS | Blogs that also feed other apps                                 | Free to about $20 a month                             | Delay, and all posts look the same     |

## 1. PostMovo: three posts from every article

A plugin fires once, with one text. A good article has material for several posts over a month: the main point, a mistake to avoid, a number, a question. In PostMovo that takes about ten minutes per article:

1. Open **Create → Feeds** and choose **Add feed**. Paste your blog's feed, `yoursite.com/feed/`. New articles appear there within about an hour.
2. On the new article, choose **Create post**. The composer opens with its title and link.
3. Choose the channels at the top. Open each row, turn on **Write a different text** and write one sentence for that network.
4. Choose **Queue** under **When to post**. Each channel takes its own next posting time.
5. When the first post is out, open it under **Posts** and choose **Duplicate**. Change the text to the next idea from the article, and under **Schedule** set a date two weeks later.

This works for [Facebook](/channels/facebook), [LinkedIn](/channels/linkedin), [Threads](/channels/threads), [Pinterest](/channels/pinterest), Bluesky, Telegram, [Tumblr](/blog/how-to-schedule-tumblr-posts) and [the other networks](/channels).

{{status:facebook,linkedin,threads,pinterest}}

[Add your blog's feed for free](https://app.postmovo.com/register)

PostMovo sends nothing from a feed by itself: you read every post before it goes out. If you want drafts without a click, [an n8n workflow](/blog/rss-to-social-media) or [an AI assistant](/agents) writes them into the same queue.

Do you already use a sharing plugin? Turn it off for the networks you plan in PostMovo. Two tools on the same account are the usual reason for double posts.

## 2. Jetpack Social: a link at the moment of publishing

Jetpack is made by Automattic, the company behind WordPress.com. The free version [shares without a limit](https://jetpack.com/social/) to Facebook, Instagram, Threads, Bluesky, LinkedIn, Mastodon, Nextdoor and Tumblr.

1. In WordPress, install the Jetpack or Jetpack Social plugin and connect it to a WordPress.com account.
2. Open Jetpack › Social and choose Connect an account.
3. Pick the network, sign in there and confirm. Instagram needs a business account.
4. Check that "Automatically share your posts to your connected social accounts" is on.
5. Write a post. Before you publish, the Jetpack panel shows where it will go and lets you change the message.

The [paid version](https://jetpack.com/social/) costs $9.95 per month when billed yearly, with a lower price in the first year. It adds a separate message and picture for each network. Two things surprise people: X is not on the list, and [the LinkedIn connection ends every two months](https://jetpack.com/support/jetpack-social/connecting-to-social-networks/), so put a reminder in your calendar.

## 3. Other plugins

| Plugin                                                                                  | Price today                                     | Why people choose it                        |
| --------------------------------------------------------------------------------------- | ----------------------------------------------- | ------------------------------------------- |
| [Blog2Social](https://en.blog2social.com/pricing/)                                      | Free, or from $8 a month billed yearly          | Up to 23 networks, a separate text for each |
| [FS Poster](https://www.fs-poster.com/pricing)                                          | $65 a year for one site, $45 in the first year  | One yearly price, many networks             |
| [Revive Social](https://revive.social/plugins/revive-old-post/), before Revive Old Post | Free, or $129 a year ($99 on offer in December) | Shares older posts again                    |

Read the small print on X. The network charges tools for posting, and tools pass this on. At Blog2Social, X is an extra from $14.99 a month on top of a paid plan. Revive Social lists X in [its free version](https://wordpress.org/plugins/tweet-old-post/), while Instagram and LinkedIn need the paid one.

Every plugin runs inside your website. Keep it updated, and remove the ones you stopped using.

## 4. RSS and an automation service

An automation service checks your feed and starts several jobs when something new appears, such as a Telegram post and a row in a table.

- [IFTTT](https://ifttt.com/plans) is free for simple rules and checks about every hour. The Pro plan at $7.99 a month checks every five minutes.
- [Zapier](https://zapier.com/pricing) has a free plan with 100 tasks a month. The next plan starts at $19.99 a month, billed yearly.
- n8n is free if you host it yourself.

[RSS to social media](/blog/rss-to-social-media) compares them and shows an n8n workflow that never posts an article twice.

## One article, four texts

Automatic posts are easy to spot: the title, a link, the same on every network. One idea from the article works better than "New blog post: Sourdough basics".

| Network  | Text                                                                                              |
| -------- | ------------------------------------------------------------------------------------------------- |
| Mastodon | We halved the flour on our work table and the dough got better. Here is why, with photos. #Baking |
| Bluesky  | Sourdough needs less flour than you think. We halved ours, and the crumb opened up.               |
| LinkedIn | Our bakers throw away less flour since we changed one habit. The habit takes no time at all.      |
| Telegram | New on the blog: the wet-hands method for sticky dough. Five minutes to read.                     |

Three more details decide whether people click:

- **The picture.** A wide blog picture gets cut on Instagram. [The sizes for each network](/blog/social-media-image-sizes) are in one table.
- **The link.** In an Instagram caption it cannot be tapped, so make a post there that works without it.
- **The source.** Add a tag to your links and you see which network sent readers. [UTM links](/blog/utm-links-for-social-media) shows how.

## The other way around: publish to WordPress from your calendar

If you plan the whole week in one calendar, the blog can be in it too. WordPress allows this without a plugin, through application passwords. Such a password lets one tool publish for you, [cannot be used to sign in to your dashboard](https://developer.wordpress.org/advanced-administration/security/application-passwords/), and can be removed at any time.

1. In WordPress, go to Users › Profile and find Application Passwords. Type a name such as "PostMovo", create the password and copy it. WordPress shows it once.
2. In PostMovo, open **Connections**, choose **New connection**, then **Connect** beside [WordPress](/channels/wordpress), and enter your site address, your user name and this password.
3. Choose **Create post** and write the post. Set the title, category, tags and excerpt, and choose whether the first picture becomes the featured image.
4. Under **Publish as**, choose published, draft, pending review or private. Then choose **Schedule** and pick the day.

Draft is the careful choice: the text lands in WordPress, and you check the layout before it goes live. For long articles with many blocks, the WordPress editor is still the better place to write. For short news it saves a trip.

## Which way should you choose?

- **You want readers, and more than one visit from each article:** PostMovo, with several posts per article in a [content calendar](/blog/social-media-content-calendar).
- **You only want a link to appear:** a sharing plugin does that.
- **A new article should start several jobs:** RSS with n8n, and PostMovo as the last step.

## Frequently asked questions

### How do I automatically post from WordPress to Facebook?

Connect your Facebook Page to PostMovo, add your blog's feed under **Create → Feeds**, and choose **Create post** on each new article, then **Queue**. It takes the next free posting time. A plugin such as Jetpack Social shares the title and link at the moment you publish.

### Is there a free plugin to auto-post WordPress to social media?

Yes. Jetpack Social has no limit on shares in its free version. Blog2Social and Revive Social have free versions with fewer networks.

### Can WordPress post to Instagram automatically?

WordPress itself does not. In PostMovo you turn an article from your feed into an Instagram post with its own picture and caption. You need a Business or Creator account, and links in the caption cannot be tapped.

### Why did Jetpack stop sharing to LinkedIn?

Most likely the connection ran out. It has to be renewed every two months under Jetpack › Social.

### Can I schedule WordPress posts and social posts together?

Yes. Connect WordPress and your networks to PostMovo as channels, and both stand on the same calendar. WordPress counts as one channel.
