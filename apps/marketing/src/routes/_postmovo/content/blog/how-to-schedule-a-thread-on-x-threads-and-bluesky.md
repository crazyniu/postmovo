To schedule a thread as one unit, you need a scheduling tool. X schedules only single posts, Bluesky has no scheduler, and Threads does not say whether its own one takes a chain. In a tool such as PostMovo you write all parts in one post, give them one time, and they go out together, in order.

## What each network can do by itself

| Network  | Single post                                     | A chain of several posts                                       |
| -------- | ----------------------------------------------- | -------------------------------------------------------------- |
| X        | Yes, with the calendar icon in the web composer | No                                                             |
| Threads  | Yes, in the app and on the web                  | Unclear: Meta does not say, so test it with two harmless posts |
| Bluesky  | No, only drafts                                 | No                                                             |
| Mastodon | Through other apps, such as Phanpy              | Not in Mastodon itself                                         |

On X and Threads there is a workaround without any tool. Schedule the first part, keep the rest in a note, and reply to your own post by hand once it is live. That works when you are awake at that hour.

## Schedule a thread in PostMovo

A thread is one post with several parts. This is how to queue one for [X](/channels/x), [Threads](/channels/threads), [Bluesky](/channels/bluesky) and [Mastodon](/channels/mastodon):

1. Choose **New connection** on the **Connections** page and connect your accounts. Bluesky asks for your handle and an app password, the others open their own sign-in page.
2. Choose **Create post**, and check at the top that the right channels are chosen.
3. Write the first part. Choose **Add post** under the text for the second one, and repeat. Each part has its own text and its own pictures.
4. Drag the handle beside a part to change the order.
5. Open each channel's row. It says what that network still needs, such as a shorter part. Turn on **Write a different text** to write that channel's version.
6. Under **When to post**, choose **Queue** for each channel's next free posting time, or **Schedule** for a date and time.

On the calendar the whole thread is one entry, and you drag it to move it. After it went out, replies from all four networks arrive in the [Inbox](/features/community).

{{status:threads,x}}

[Schedule your first thread for free](https://app.postmovo.com/register)

There is no limit on scheduled threads in [PostMovo's plans](/pricing). If you add a channel that has no threads, such as Discord, the composer joins the parts into one message and says so.

### Write the X version first

280 characters is the tightest limit, and a thread that fits there fits everywhere. Every part counts as one post on X, and a PostMovo plan holds from 100 of them a month. Threads, Bluesky and Mastodon have no such number.

## The limits, network by network

| Network  | Characters per part           | Counting                             | Media per part             |
| -------- | ----------------------------- | ------------------------------------ | -------------------------- |
| X        | 280, far more for subscribers | Every link counts as 23              | 4 images or 1 video        |
| Bluesky  | 300                           | Links count in full, an emoji is one | 10 images or 1 video       |
| Threads  | 500                           | An emoji counts for more than one    | Up to 10 photos and videos |
| Mastodon | 500 on most servers           | Every link counts as 23              | 4 images or 1 video        |

A point that fits in one part on Threads may need two on X. Eight parts on X often become five on Threads.

## Write a thread that holds together

Readers see the first part in their feed and open the rest if it earns their interest. Some see only a part from the middle, because somebody shared it.

1. Write the first part last. It states the result of the whole thread, without "a thread" or an arrow.
2. Give every part one idea. If it contains "and also", split it.
3. Make each part readable alone.
4. Put the link in the last part, with one sentence about what is behind it.
5. Cut every part the thread works without.

Here is a finished one for a bakery. Every part has fewer than 160 characters, so it fits all four networks unchanged:

```text
1  Our sourdough got better when we used less flour. Not in the dough: on
   the table. Here is what changed in our bakery, in four steps.

2  A sticky dough makes you reach for flour. Every handful goes into the
   loaf, and the dough ends up drier than the recipe. That is why the
   crumb turned dense.

3  Now we wet our hands and the scraper instead. Water keeps the dough from
   sticking and changes the recipe far less. Dip your fingers again before
   every fold.

4  Give it three tries. The first one feels wrong, because wet dough moves
   more. By the third, you will stop looking for the flour bag.

5  The full method with photos of each fold is on our blog. Which step do
   you want to see on video? https://example.com/wet-hands
```

The numbers only show the parts here. If you number them in the text (1/5), do it last, when the count is final.

## One thread, three versions

The text above fits everywhere, and it still should not look the same everywhere.

- **Bluesky:** keep five parts, and add a picture with a description to part three.
- **Threads:** join parts two and three. They belong together, and 500 characters leave the room.
- **X:** change the first line. "We stopped flouring our table" is shorter and makes people ask why.
- **Mastodon:** add two or three hashtags to the first part, since people find posts there by tags.

[Cross-posting without sounding like a robot](/blog/cross-post-without-sounding-like-a-robot) has the same exercise for single posts. An assistant can do the first version: [connect Claude or ChatGPT](/agents), give it the strongest thread, and ask for a draft per channel.

## Be there when it goes out

A thread invites replies. Schedule it for an hour when you can answer, and reply under the part a question refers to. If someone finds a mistake, thank them and correct it in a reply.

Use a single post when the idea fits in one breath. Four to eight parts is enough for most ideas. If it needs fifteen, publish an article and write a five-part thread about it.

## Frequently asked questions

### Can you schedule a thread on X?

Not in X's own composer, which schedules single posts. PostMovo publishes all parts at the time you choose, on every plan. [How to schedule posts on X](/blog/how-to-schedule-posts-on-x) shows the built-in way for one post.

### Can you schedule a thread on Threads?

Single posts, yes. For a chain, Meta gives no clear answer about its own scheduler. In PostMovo a chain for Threads is one post with several parts. The other rules are in [how to schedule Threads posts](/blog/how-to-schedule-threads-posts).

### Can I schedule a Bluesky thread for free?

Bluesky itself has no scheduler, so you need a tool. PostMovo is free for the first {{trial}} days, with threads and Bluesky in every plan.

### How long should a thread be?

Four to eight parts is a sensible range for most ideas. If you pass ten, an article with a short thread about it serves readers better.

### Can I post the same thread to X, Threads and Bluesky?

Yes, if every part stays under 280 characters. Change at least the first line for each network, so that the three do not read as copies.
