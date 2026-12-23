Bluesky has no scheduler of its own: the app saves drafts, but somebody still has to press Post. To schedule a Bluesky post, connect your account to a scheduling tool and give the post a time there. PostMovo does this on its free plan, with an app password instead of your real one, for single posts, threads, pictures and video.

## Can you schedule posts in the Bluesky app?

No. We looked through Bluesky's [release notes](https://github.com/bluesky-social/social-app/releases) up to version 1.139.1 from December 18, 2026, and found no scheduling. Drafts arrived in February 2026. They are useful for a post that is not finished, and they do not send themselves.

Third-party tools can do it. Bluesky is built on an open protocol, so a tool needs no lengthy approval, and nearly every scheduler supports it.

## Schedule a Bluesky post in PostMovo

[Bluesky](/channels/bluesky) is open on every plan. The first post takes about five minutes, and most of that is the app password.

### Connect your account

1. In Bluesky, open **Settings**, then **Privacy and security**, then **App passwords**. Create one and name it "PostMovo".
2. Copy the password. Bluesky shows it once.
3. In PostMovo, choose **+** beside **Channels** and pick Bluesky.
4. Enter your handle and the app password. The channel appears in the sidebar.

An app password lets a tool post for you. It cannot delete your account or change your main password, and you can revoke it in the same place at any time. Never give a tool your main password.

### Queue the post

1. Open the gear beside the channel's name and set its posting times, for example weekdays at 9:00 and 18:00 in your readers' time zone.
2. Choose **New** and write the post. The counter follows Bluesky's own way of counting.
3. Add pictures or a video. Select **ALT** on a picture to describe it.
4. Choose **Add to Queue**. The post takes the channel's next free posting time. For an exact minute, open the menu beside the button and choose **Custom time**.
5. For a thread, choose **Add post** under the text and write the next part. All parts go out together, in order.

After its time, the post moves from **Queue** to **Sent**, with a link to the live post. Replies arrive in [Community](/features/community), where you can answer them.

[Connect your Bluesky account for free](https://app.postmovo.com/register)

The Free plan holds 10 scheduled posts per channel and one scheduled thread at a time. That is two posts every weekday for a week. [Paid plans](/pricing) have no such limit.

## Bluesky limits a scheduled post has to fit

| What                        | Limit                                   |
| --------------------------- | --------------------------------------- |
| Text                        | 300 characters                          |
| Pictures per post           | 10                                      |
| Size of a picture           | 2 MB                                    |
| Video                       | 1 per post, up to 10 minutes and 300 MB |
| Pictures and video together | Not possible                            |

Older guides still say four pictures and three minutes of video. Both limits have grown. The video numbers are in [the source code of the app](https://github.com/bluesky-social/social-app/blob/main/src/lib/constants.ts), and Bluesky announced [posts with up to ten pictures](https://github.com/bluesky-social/atproto/discussions/5032) in 2026.

The composer checks these before you can schedule. A picture that is too large gets a smaller copy for Bluesky, and your original stays in the library. Three details about the text:

- **Characters are counted as people see them.** A flag or a family emoji is one character.
- **Links count in full.** X counts every link as 23 characters. Bluesky counts what is written in the post.
- **You get one correction, within five minutes.** Bluesky [added post editing in December 2026](https://www.thurrott.com/cloud/345046/bluesky-adds-five-minute-window-for-editing-posts): once per post, and the old version stays visible. If a post goes out while you are away, that window is gone. Read it before you schedule it.

## Check links, tags and the link card

On Bluesky a link in plain text is not a link by itself. The app that writes the post has to [mark the exact position](https://bsky.network/docs/about-bluesky-content/post-richtext/) of every link, mention and hashtag. The card with a picture and a title is attached by that app as well.

PostMovo marks links and hashtags for you and builds the card from the first link in the text. A post with pictures or a video has no card, because Bluesky allows only one of them. Whichever tool you use, send one test post with a link and a hashtag, and tap both.

## Fill a week in one sitting

The accounts that people answer on Bluesky sound like a person who talks to others. A queue helps if it leaves you time for that.

1. Write five short posts: one thing you learned, one question, one picture of your work, one opinion, one link with the point said first.
2. Add one to three hashtags where they fit. Many feeds are built on them. [How many hashtags to use](/blog/how-many-hashtags-to-use) has the details.
3. Add all five to the queue and open the calendar. Drag a post if two similar ones stand side by side.
4. Pick hours when you can come back and answer.

For followers, continue with [how to grow on Bluesky](/blog/how-to-grow-on-bluesky).

## Send the same post to Mastodon and Threads

The three networks look alike, and the limits differ.

|                     | Bluesky        | Mastodon            | Threads         |
| ------------------- | -------------- | ------------------- | --------------- |
| Characters          | 300            | 500 on most servers | 500             |
| Tags                | 1 to 3         | 2 to 5              | 1 topic         |
| Finding new readers | Feeds, reposts | Tags, boosts        | Recommendations |

In PostMovo you add [Mastodon](/channels/mastodon) and [Threads](/channels/threads) to the same post. Write the Bluesky version first, since it is the shortest. Then open the tab of the other channel, turn off **Shared content** and add the sentence that did not fit. [Mastodon scheduling](/blog/how-to-schedule-mastodon-posts) has its own rules, and its servers can hold a post for you.

{{status:threads}}

## If a scheduled post did not go out

Failed posts are at the top of **Sent**, each with the network's reason and a **Retry** button.

- **The app password was revoked,** or you changed your handle. Choose **Refresh connection** for the channel and sign in again.
- **The text is over 300 characters** after a link was added.
- **The video is not an MP4,** or it is longer than 10 minutes.
- **The post waits, but nothing happens.** Check that the channel does not say **Queue paused**.

## Frequently asked questions

### Does Bluesky have a post scheduler?

No, not as of December 2026. The app has drafts. For scheduling you need a third-party tool.

### Can I schedule Bluesky posts for free?

Yes. Several tools include Bluesky in their free plan. PostMovo does, with up to three channels and 10 scheduled posts per channel.

### Is it safe to give a tool access to Bluesky?

Yes, if you use an app password or a sign-in on Bluesky's own page, and never your main password. You can take the access back in the Bluesky settings.

### Can I schedule a thread on Bluesky?

Yes, with a tool that supports threads. All parts are published together, in order. PostMovo's Free plan includes one scheduled thread at a time.

### Can I edit a scheduled Bluesky post?

Until it goes out, yes, in the tool you scheduled it with. After that, the Bluesky app allows one edit in the first five minutes.
