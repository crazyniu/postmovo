The easiest way to share new WordPress posts automatically is Jetpack Social. The plugin is free, connects to eight networks including Facebook, Instagram, Threads and LinkedIn, and shares a post the moment you publish it. If you need X, or want old posts shared again, you need a different plugin. If you want a different text for each network at a better time, use a scheduler instead.

This guide compares four ways, with prices from December 2026. Then it turns the question around: how to write a WordPress post in a scheduler.

## Four ways at a glance

| Way                         | Good for                              | Cost                         | Weak point                         |
| --------------------------- | ------------------------------------- | ---------------------------- | ---------------------------------- |
| Jetpack Social              | Most blogs                            | Free, or $9.95 a month       | No X                               |
| Other plugins               | More networks, old posts shared again | From $0 to about $29 a month | More settings on your site         |
| Automation service with RSS | Blogs that also feed other apps       | Free to about $20 a month    | Delay, and all posts look the same |
| Scheduler                   | People who write for each network     | Free plans exist             | You still press the button         |

## 1. Jetpack Social

Jetpack is made by Automattic, the company behind WordPress.com. The free version [shares without a limit](https://jetpack.com/social/) to Facebook, Instagram, Threads, Bluesky, LinkedIn, Mastodon, Nextdoor and Tumblr.

1. In WordPress, install the Jetpack or Jetpack Social plugin and connect it to a WordPress.com account.
2. Open Jetpack › Social and choose Connect an account.
3. Pick the network, sign in there and confirm. Instagram needs a business account.
4. Check that the switch "Automatically share your posts to your connected social accounts" is on.
5. Write a post. Before you publish, the Jetpack panel shows where it will go and lets you change the message.

The [paid version](https://jetpack.com/social/) costs $9.95 per month when billed yearly, with a lower price in the first year. It adds a separate message and picture for each network, templates, and a tool that makes share images.

Two things surprise people. X is not on the list. And [the LinkedIn connection ends every two months](https://jetpack.com/support/jetpack-social/connecting-to-social-networks/), so put a reminder in your calendar.

## 2. Other plugins

| Plugin                                                                                  | Price today                                     | Why people choose it                        |
| --------------------------------------------------------------------------------------- | ----------------------------------------------- | ------------------------------------------- |
| [Blog2Social](https://en.blog2social.com/pricing/)                                      | Free, or from $8 a month billed yearly          | Up to 23 networks, a separate text for each |
| [FS Poster](https://www.fs-poster.com/pricing)                                          | $65 a year for one site, $45 in the first year  | One yearly price, many networks             |
| [Revive Social](https://revive.social/plugins/revive-old-post/), before Revive Old Post | Free, or $129 a year ($99 on offer in December) | Shares older posts again                    |

Read the small print on X. The network charges tools for posting, and tools pass this on. At Blog2Social, for example, X is an extra from $14.99 a month on top of a paid plan. Revive Social lists X in [its free version](https://wordpress.org/plugins/tweet-old-post/), while Instagram and LinkedIn need the paid one.

Every plugin also runs inside your website. Keep it updated, and remove the ones you stopped using.

## 3. RSS and an automation service

Every WordPress blog has a feed at `yoursite.com/feed/`. An automation service checks it and posts when something new appears.

- [IFTTT](https://ifttt.com/plans) is free for simple rules and checks about every hour. The Pro plan at $7.99 a month checks every five minutes.
- [Zapier](https://zapier.com/pricing) has a free plan with 100 tasks a month. The next plan starts at $19.99 a month, billed yearly.
- n8n is free if you host it yourself. We show a setup in [automate social media with n8n](/blog/automate-social-media-with-n8n).

This way is useful when a new post should do several things, such as post to Telegram and add a row to a table. The details and the traps are in [RSS to social media](/blog/rss-to-social-media).

## 4. A scheduler

A scheduler does not fire when you press Publish. You plan a few posts about the article instead, each with its own text and its own day. That is more work, about ten minutes per article, and the result is usually better.

We make one, so read this with that in mind. In PostMovo you add your blog's feed under Create › Feeds. New articles show up there within about an hour, and Create post turns one into a draft with the title and link. You then write a version for each channel and choose the times. It does not send anything by itself, on purpose.

Its weak point for this job is the list of networks. Bluesky, Mastodon, [Tumblr](/blog/how-to-schedule-tumblr-posts), Telegram, Discord and [others](/channels) are open today. Facebook, Instagram, Threads, LinkedIn, X and Pinterest are not open yet. If those are your main networks, Jetpack Social is the better choice right now.

## Can people follow the blog itself?

Yes, and it is free. The [ActivityPub plugin](https://wordpress.org/plugins/activitypub/) gives your blog an address that people on Mastodon can follow. New posts then appear in their feed, and their replies arrive as comments on your site. It only covers posts you publish after you install it. If the idea is new to you, start with [what is the fediverse](/blog/what-is-the-fediverse).

## How to avoid the robotic look

Automatic posts are easy to spot: the title, a link, nothing else, the same on every network, always one second after publishing. Five changes fix most of it.

1. **Write the share text yourself.** Jetpack and most plugins have a field for it. One sentence that says what the reader gets is enough.
2. **Take one idea from the article.** "Sourdough needs less flour than you think" works better than "New blog post: Sourdough basics".
3. **Change the picture where the network needs it.** A wide blog picture gets cut on Instagram. Sizes are in [social media image sizes](/blog/social-media-image-sizes).
4. **Turn off networks where a link is no use.** On Instagram a link in the caption cannot be tapped.
5. **Share more than once.** A good article gives you three or four posts over a month: the main point, a mistake to avoid, a number, a question.

Here is one article, shared in three ways:

| Network  | Text                                                                                              |
| -------- | ------------------------------------------------------------------------------------------------- |
| Mastodon | We halved the flour on our work table and the dough got better. Here is why, with photos. #Baking |
| LinkedIn | Our bakers throw away less flour since we changed one habit. The habit takes no time at all.      |
| Telegram | New on the blog: the wet-hands method for sticky dough. Five minutes to read.                     |

> **Tip:** Add a tag to your links so you can see later which network sent readers. [UTM links for social media](/blog/utm-links-for-social-media) shows how.

More examples are in [cross-post without sounding like a robot](/blog/cross-post-without-sounding-like-a-robot).

## The other way around: publish to WordPress from a scheduler

Some teams plan everything in one calendar and want the blog in it too. WordPress allows this without a plugin, through application passwords. An application password lets one tool publish for you, [cannot be used to sign in to your dashboard](https://developer.wordpress.org/advanced-administration/security/application-passwords/), and can be removed at any time.

1. In WordPress, go to Users › Profile and find Application Passwords.
2. Type a name such as "Scheduler" and create the password. WordPress shows it once, so copy it.
3. In [PostMovo](/channels/wordpress), connect a channel, choose WordPress and enter your site address, your user name and this password.
4. Write the post, set the title, category, tags and excerpt, and choose whether the first picture becomes the featured image.
5. Under Publish as, choose published, draft, pending review or private. Then pick the day.

Draft is the careful choice. The text lands in WordPress, and you check the layout there before it goes live. For long articles with many blocks, the WordPress editor is still the better place to write. For short news it saves a trip. [The Free plan](/pricing) includes it.

## Which way should you choose?

- **One blog, common networks, no budget:** Jetpack Social, free.
- **You need X or want old articles shared again:** Blog2Social, FS Poster or Revive Social.
- **A new article should start several jobs:** RSS with IFTTT, Zapier or n8n.
- **You care about each post's text and time:** a scheduler, with a [content calendar](/blog/social-media-content-calendar).

Use one way per network. Two tools on the same account are the usual reason for double posts.

## Frequently asked questions

### How do I automatically post from WordPress to Facebook?

Install Jetpack Social, open Jetpack › Social, connect your Facebook page and leave automatic sharing on. Every new post is then shared when you publish it.

### Is there a free plugin to auto-post WordPress to social media?

Yes. Jetpack Social has no limit on shares in its free version. Blog2Social and Revive Social have free versions with fewer networks.

### Can WordPress post to Instagram automatically?

Yes, with Jetpack Social and an Instagram business account. The post needs a picture, and links in the caption cannot be tapped.

### Why did Jetpack stop sharing to LinkedIn?

Most likely the connection ran out. It has to be renewed every two months under Jetpack › Social.

### Does auto-posting hurt reach?

We know of no network that says so. Posts with only a title and a link give people little reason to react, and that is the real problem.
