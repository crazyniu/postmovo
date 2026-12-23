Mastodon servers can hold a post and publish it later, but the official website and apps have no button for it. To schedule a post you need another app that shows the function, such as Phanpy or Elk in the browser and Tusky on Android, or a scheduling tool that you connect to your account.

Both ways are free to start. This guide shows the steps, the limits, and the Mastodon habits that matter when a post goes out without you.

## Can you schedule posts on Mastodon?

Yes, through the server. Mastodon's interface for apps has a field called `scheduled_at`. An app sends the post with a date, and [the time must be at least five minutes in the future](https://docs.joinmastodon.org/methods/statuses/). The server keeps the post and publishes it. Your phone and computer can be off.

What is missing is the button. Mastodon 5.0 brought [a new web interface and composer in December 2026](https://github.com/mastodon/mastodon/releases/tag/v5.0.0), and its release notes mention no scheduling. The [request for a scheduling page](https://github.com/mastodon/mastodon/issues/10088) was still open when we checked on December 23, 2026.

So the question is which app you use on top of your account. You keep the same account and the same server. You only sign in through a different app.

## Apps that can schedule Mastodon posts

The guide site fedi.tips keeps [a list of apps with scheduling](https://fedi.tips/scheduling-posts-on-mastodon/). These are on it, plus Elk, which added the function later:

| Where           | App                                     | Good to know                                                                                |
| --------------- | --------------------------------------- | ------------------------------------------------------------------------------------------- |
| Browser         | [Phanpy](https://phanpy.social)         | Has a page with all scheduled posts                                                         |
| Browser         | [Elk](https://elk.zone)                 | Scheduling [came in December 2025](https://github.com/elk-zone/elk/pull/3476)               |
| Android         | Tusky, Fedilab, Moshidon, Subway Tooter | Tusky is free and well known                                                                |
| iPhone and iPad | Mona                                    | Scheduling is [a paid Pro feature](https://apps.apple.com/us/app/mona-classic/id1659154653) |
| Linux, Windows  | Tuba                                    | Desktop app                                                                                 |

The popular iPhone app Ice Cubes does not have it yet. Its [request](https://github.com/Dimillian/IceCubesApp/issues/1892) is still open.

## How to schedule a post with Phanpy

Phanpy runs in the browser on any computer or phone, so it is the quickest way to try this.

1. Open phanpy.social and sign in with your server's address.
2. Start a new post and write it.
3. Choose the clock icon, Schedule post.
4. Pick the date and time. Phanpy accepts [between 6 minutes and 90 days ahead](https://github.com/cheeaun/phanpy/blob/main/src/components/ScheduledAtField.jsx).
5. The send button now says Schedule. Press it.

Your waiting posts are on the Scheduled Posts page, where you can give a post a new time or delete it.

Changing the text is harder. Mastodon lets an app [change the time of a scheduled post](https://docs.joinmastodon.org/methods/scheduled_statuses/), and nothing else. To fix a typo, delete the scheduled post and write it again.

## Limits of scheduled posts

These limits come from [Mastodon's own code](https://github.com/mastodon/mastodon/blob/main/app/models/scheduled_status.rb) and count per account:

- At most 300 posts can wait at the same time.
- At most 25 can be planned for the same day.
- A post must be at least 5 minutes ahead.
- Scheduled posts belong to the server where you made them. If you move your account to another server, [they do not come along](https://fedi.tips/scheduling-posts-on-mastodon/).

## Limits of the post itself

A normal Mastodon server allows the following, according to [the official posting guide](https://docs.joinmastodon.org/user/posting/):

| What     | Default limit                                  |
| -------- | ---------------------------------------------- |
| Text     | 500 characters                                 |
| Links    | Always count as 23 characters                  |
| Mentions | Only the user name counts, not the server name |
| Pictures | 4 per post, 16 MB each                         |
| Video    | 1 per post, up to 99 MB                        |
| Poll     | 4 choices                                      |

The word "default" matters. Whoever runs a server can set another text limit, and some allow much more. Look at the counter in the composer of your own server. Good tools ask the server for its limits instead of assuming 500. For other networks, see [character limits for every network](/blog/social-media-character-limits).

## Content warnings and alt text

Two habits are stronger on Mastodon than elsewhere, and a scheduled post should follow them too.

**Content warnings.** A post can carry a short line, and the text stays folded until the reader opens it. People use it for heavy topics, spoilers and politics. The warning [counts toward the character limit](https://github.com/mastodon/mastodon/blob/main/app/validators/status_length_validator.rb), so a 40-character warning leaves 460 for the text. If your post has pictures, they are hidden as well. Read your server's rules, because some ask for warnings on certain topics.

**Alt text.** Describe every picture in one or two plain sentences. Blind readers hear the description, and on Mastodon people will ask for it if it is missing. Say what is in the picture and why it is there: "Three loaves of rye bread on a wooden table, the left one cut open."

Two smaller things help as well. Write hashtags with capitals (#RyeBread), so that screen readers can say the words. And add them on purpose, because hashtags are one of the main ways strangers find a post. We wrote more on that in [how many hashtags to use](/blog/how-many-hashtags-to-use).

## When a scheduling tool makes more sense

An app like Phanpy is enough if Mastodon is your only network and you plan a few posts a week. A separate tool helps when:

- The same news also goes to [Bluesky](/blog/how-to-schedule-bluesky-posts), YouTube or Telegram.
- You want a queue with fixed posting times instead of picking a date for every post.
- You want to edit the text of a waiting post.
- Someone else should read the post before it goes out.

We make one of these tools, so weigh this part with that in mind. In [PostMovo](/channels/mastodon), Mastodon is open on every plan, and [the Free plan](/pricing) covers three channels with ten waiting posts each.

1. Connect a channel, choose Mastodon and enter your server's address. You sign in on your own server's page, so PostMovo never sees your password.
2. Choose New, pick your Mastodon channel and write the post.
3. Add up to four pictures and describe each one under ALT.
4. Open the channel's tab, then the menu with the three dots and Platform settings. There you set the visibility, the content warning, the language and a poll.
5. Choose Add to Queue, or Custom time for an exact minute.

Until the time comes the post waits in PostMovo and not on your server, so you can change everything about it. Replies show up in [the comment inbox](/features/community). There are weak points too. PostMovo has no timeline to read, so you still need a Mastodon app for conversations. If you only post on Mastodon, Phanpy or Tusky is the simpler choice.

Free alternatives you can run yourself are in [open source social media schedulers](/blog/open-source-social-media-schedulers).

## How to plan a week on Mastodon

Say you run a small bookshop. A calm week could look like this:

| Day       | Scheduled                              | Live                          |
| --------- | -------------------------------------- | ----------------------------- |
| Monday    | A photo of new arrivals, with alt text | Answer replies in the evening |
| Wednesday | A question about favorite first lines  | Join two conversations        |
| Friday    | Saturday's reading, with time and link | Boost a local author's post   |

The right-hand column is not optional. Mastodon shows people the accounts they follow and the posts those accounts boost. An account that only sends and never answers gives nobody a reason to boost it.

> **Tip:** Check your queue when bad news breaks. A cheerful scheduled post looks cold on the wrong day, and on Mastodon people will tell you.

If you want to be found beyond your own server, it helps to know how servers connect. We explain that in [what is the fediverse](/blog/what-is-the-fediverse).

## Frequently asked questions

### Can I schedule posts in the official Mastodon app?

No. The official website and apps have no scheduling button, even in version 5.0. The server supports it, so other apps such as Phanpy, Elk and Tusky can do it with the same account.

### Where can I see my scheduled Mastodon posts?

In the app where you can also schedule, for example on the Scheduled Posts page in Phanpy. The posts are stored on your server, so another app with this function can show them too. Posts planned in a separate tool such as PostMovo are listed in that tool.

### How far ahead can I schedule a Mastodon post?

The server's minimum is five minutes, and we found no maximum in the code. Single apps set their own: Phanpy stops at 90 days.

### Can I edit a scheduled Mastodon post?

You can change its time. To change the text or the pictures, delete the scheduled post and create a new one. After a post is published you can edit it normally.

### What is the character limit on Mastodon?

500 characters by default, including the content warning. Every server can set its own limit, so look at the counter in your composer.
