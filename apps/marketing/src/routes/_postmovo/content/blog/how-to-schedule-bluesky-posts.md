Bluesky has no scheduler of its own. The app can save drafts, which arrived in February 2026, but somebody still has to press Post. If you want a post to go out while you sleep, you need a tool that is connected to your account.

This guide shows how that works, how to connect it safely, and which limits to know before you write.

## Can you schedule posts on Bluesky?

Not in the app. We looked through Bluesky's [release notes](https://github.com/bluesky-social/social-app/releases) up to version 1.139.1 from December 18, 2026, and found no scheduling feature. Drafts are there, and they are useful for ideas that are not finished.

Third-party tools can do it, and Bluesky makes it easy for them. The network is built on an open protocol, so apps need no lengthy approval. That is why nearly every scheduling tool supports it, many of them in the free plan.

## How to schedule a Bluesky post with PostMovo

Bluesky is open in PostMovo today, and [the Free plan](/pricing) covers three channels.

### Connect your account

1. In Bluesky, open Settings › Privacy and security › App passwords and create a new one. Give it a name you will recognise, such as “PostMovo”.
2. Copy the password. Bluesky shows it once.
3. In PostMovo, add a channel, choose Bluesky, and enter your handle and the app password.

An app password is not your real password. It lets a tool post for you, and it cannot delete your account or change your main password. You can revoke it in the same place at any time. Never give a tool your main password.

### Schedule the post

1. Choose New and pick your Bluesky channel, along with any others the post goes to.
2. Write the text. The counter follows Bluesky's own way of counting.
3. Add pictures or a video, and describe each picture under ALT.
4. Choose Add to Queue for the next free posting time, or Custom time for an exact one.
5. Look at it on [the calendar](/features/publish). You can drag it to another time.

For a thread, choose Add post under the text and write the next part. The whole chain goes out together. The Free plan includes one scheduled thread.

## Bluesky limits in 2026

| What                        | Limit                                   |
| --------------------------- | --------------------------------------- |
| Text                        | 300 characters                          |
| Pictures per post           | 10                                      |
| Size of a picture           | 2 MB                                    |
| Video                       | 1 per post, up to 10 minutes and 300 MB |
| Pictures and video together | Not possible                            |

Older guides still say four pictures and three minutes of video. Both limits have grown. The video numbers are in [the source code of the app](https://github.com/bluesky-social/social-app/blob/main/src/lib/constants.ts), and Bluesky announced [posts with up to ten pictures](https://github.com/bluesky-social/atproto/discussions/5032) in 2026. A tool may not support the newest limits yet.

Three details save trouble:

- **Characters are counted as people see them.** A flag or a family emoji is one character.
- **Links count in full.** X shortens them to 23 characters. Bluesky counts what is written in the post. Apps usually shorten the visible part and link the rest.
- **You get one correction, within five minutes.** Bluesky [added post editing in December 2026](https://www.thurrott.com/cloud/345046/bluesky-adds-five-minute-window-for-editing-posts): once per post, five minutes after it goes out, and the old version stays visible. If a post goes out while you are away, that window is gone, so read it before you schedule it.

## Links, mentions and tags have to be marked

This is the one technical point worth knowing. On Bluesky a link in plain text is not a link by itself. The app that writes the post has to [mark the exact position](https://bsky.network/docs/about-bluesky-content/post-richtext/) of every link, mention and hashtag. Good tools do this for you. If you try a new tool or write your own script, send one test post with a link and a mention and tap both.

The same goes for link cards. The picture and title below a link are attached by the app that writes the post. If your card is missing, it was not attached, and your website is not to blame.

## What works on Bluesky

- **Write as a person.** Company language gets little response. Many accounts with modest follower numbers have lively conversations.
- **Say it without the link first.** Give the point in the post, then the link for those who want more. Links are welcome here.
- **Describe your pictures.** Many people on Bluesky expect it, and some repost only pictures with a description.
- **Use one to three hashtags.** Feeds are often built on them. [More on tags](/blog/how-many-hashtags-to-use).
- **Reply more than you post.** Growth there comes from conversation.

A scheduled post is a start for that conversation, so choose an hour when you can come back and answer.

## Post to Bluesky, Mastodon and Threads together?

Many people do, because the format is so similar. Mind the differences.

|                     | Bluesky        | Mastodon            | Threads         |
| ------------------- | -------------- | ------------------- | --------------- |
| Characters          | 300            | 500 on most servers | 500             |
| Tags                | 1 to 3         | 2 to 5              | 1 topic         |
| Finding new readers | Feeds, reposts | Tags, boosts        | Recommendations |

Write the Bluesky version first, since it is the shortest. Then give the others an extra sentence. In PostMovo each channel keeps [its own version](/blog/cross-post-without-sounding-like-a-robot) of the text. Mastodon is open there today, and Threads follows when the network approves our app.

## If a scheduled post did not go out

- **The app password was revoked,** or you changed your handle. Reconnect the channel.
- **A picture is over 2 MB.** Export it as JPEG or WebP, at most 2,000 pixels on the long side.
- **The text is over 300 characters** after a link was added.
- **The video is not an MP4.**

PostMovo checks these limits before it accepts a schedule and shows the reason when a post fails, so you can fix it and try again.

A schedule keeps the account alive. For followers, read [how to grow on Bluesky](/blog/how-to-grow-on-bluesky). If you post on Mastodon as well, [its scheduling works differently](/blog/how-to-schedule-mastodon-posts).

## Frequently asked questions

### Does Bluesky have a post scheduler?

No, not as of December 2026. The app has drafts. For scheduling you need a third-party tool.

### Can I schedule Bluesky posts for free?

Yes. Several tools include Bluesky in their free plan. PostMovo does, with up to three channels and 10 scheduled posts per channel.

### Is it safe to give a tool access to Bluesky?

Yes, if you use an app password or a sign-in on Bluesky's own page, and never your main password. You can take the access back in the Bluesky settings.

### Can I schedule a thread on Bluesky?

Yes, with a tool that supports threads. All parts are published together, in order.

### Can I edit a scheduled Bluesky post?

Until it goes out, yes, in the tool you scheduled it with. After that, the Bluesky app allows one edit in the first five minutes.
