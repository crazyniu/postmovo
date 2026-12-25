Claude can title, describe and schedule a week of YouTube Shorts for you, once it is connected to a scheduler that holds your channel. Upload the finished clips to PostMovo, tell Claude in one line what each clip shows, and it saves five drafts. You read them, say which ones go into the queue, and approve each video with one click.

## What you do and what Claude does

| Step                                                 | Who                          |
| ---------------------------------------------------- | ---------------------------- |
| Film, edit and export the clips                      | You                          |
| Upload them to the media library                     | You                          |
| Write titles and descriptions, attach the right clip | Claude                       |
| Watch each draft once and correct it                 | You                          |
| Check the limits and fill the queue                  | Claude, when you say so      |
| Approve each video in PostMovo                       | You, one click each          |
| Upload to YouTube at the set time                    | PostMovo, with Claude closed |

Claude does not watch your clips. It works from the file name and from what you tell it, which is why one line per clip decides how good the titles are.

## Set it up once

1. Sign up for PostMovo, open **Connections**, choose **New connection**, then **Connect** beside [YouTube](/channels/youtube), and sign in with the Google account that manages the channel.
2. Open **Posts → Queues**, choose **Configure** in the channel's row and set its posting times, for example weekdays at 17:00 in your viewers' time zone.
3. In Claude, open **Customize › Connectors**, choose **Add custom connector**, name it PostMovo and paste the address below. Leave the client ID and the secret empty.
4. Choose **Connect**, sign in, pick the workspace and choose **Allow access**. Then turn PostMovo on in the chat's connector controls.

```text
https://mcp.postmovo.com
```

If a step looks different in your version, [the longer walkthrough for Claude](/blog/schedule-social-media-posts-with-claude) has the details.

## Upload the clips and test the connection

In PostMovo, open **Media library** and drop the week's files on the page. Give them names that say what they show: `pricing-mistake.mp4`, not `IMG_4471.mp4`. Then ask Claude for something harmless:

```text
List the five newest videos in my PostMovo media library with file
name, length and size. Do not change anything.
```

If the five names come back, Claude has the right workspace and the right files.

## Ask for five drafts

```text
Create one YouTube Short draft for each of these clips from my
PostMovo media library, on my YouTube channel:

pricing-mistake.mp4: I charged by the hour and lost my first client
desk-setup.mp4: how I film alone in a small room
three-questions.mp4: what I ask before I accept a project
cut-long-video.mp4: how a 40 minute video becomes 5 Shorts
year-one.mp4: what I would do differently in my first year

For each: a title under 60 characters that says what the viewer gets,
and two plain sentences as description. No hashtags, nothing I did
not tell you. Privacy public. Stop after creating the drafts, then
list clip, title and title length.
```

The answer should look like this example:

| Clip                  | Title                                            | Characters |
| --------------------- | ------------------------------------------------ | ---------- |
| `pricing-mistake.mp4` | The pricing mistake that cost me my first client | 48         |
| `desk-setup.mp4`      | My desk setup for filming alone in a small room  | 47         |
| `three-questions.mp4` | Three questions I ask before I take on a project | 48         |
| `cut-long-video.mp4`  | How I cut a 40 minute video into 5 Shorts        | 41         |
| `year-one.mp4`        | What I would do differently in year one          | 39         |

YouTube allows 100 characters, but the Shorts feed shows far fewer. Under 60 is a safe habit, with the point in the first words.

## Read the drafts, then fill the queue

Open **Posts → All posts**, filter by the status **Draft** in PostMovo and look at each one. It takes a few minutes, and four things can be wrong:

- **The clip.** Play it. Does it match the title?
- **The promise.** Does the clip keep what the title says?
- **Made-up facts.** A price, a number or a result you never mentioned.
- **The settings in the YouTube row.** Privacy, playlist, and whether the video is made for kids.

Correct a draft by hand or tell Claude what to change. Then hand over the rest:

```text
Validate the five drafts. Add the ones that pass to my YouTube
channel's queue in this order: 1, 3, 4, 2, 5. Tell me the day and
time of each, and what is wrong with any that did not pass.
```

Each Short takes the channel's next free posting time. With one time per weekday, five drafts fill Monday to Friday.

One click per Short is left for you, because YouTube wants a person to approve every upload. PostMovo notifies you. Open the notification, look at the video and choose **Approve video**. Claude cannot do this step for you. If it changes the video, the title or a setting later, PostMovo asks you again. A Short you add to the queue yourself is approved by that.

{{status:tiktok,instagram}}

[Queue your next five Shorts for free](https://app.postmovo.com/register)

Ten Shorts are two weeks of one every weekday. PostMovo starts the upload at the scheduled time, and YouTube then needs a moment to process the file.

## Send the same clip to TikTok and Instagram

If you connect [TikTok](/channels/tiktok) and [Instagram](/channels/instagram) as well, one more sentence in the prompt covers them: "Add my TikTok and Instagram channels to each draft, each with a caption of its own." The same file becomes a TikTok and a Reel. Look at the caption in each channel's row before you approve the drafts, because YouTube needs a title and the other two a first line.

## Let the numbers write the next batch

After two or three weeks, start the session with a look back:

```text
Read the results of my YouTube Shorts from the last 30 days.
List them by views with their titles. What do the best three titles
have in common? Say how sure you can be with this few videos.
Do not create anything yet.
```

Use the answer for the next batch, and change only one thing at a time: the topic, the title style or the hour. [More views on Shorts](/blog/how-to-get-more-views-on-youtube-shorts) explains which numbers matter.

The weekly routine is then short: export, upload, paste the five lines, read five drafts, approve five Shorts. If you would rather do it without an assistant, [Studio and the composer](/blog/how-to-schedule-youtube-videos-and-shorts) work as well.

## What stops an upload

| Rule             | Limit                                                                                  |
| ---------------- | -------------------------------------------------------------------------------------- |
| Length and shape | Up to three minutes, vertical or square. Otherwise YouTube treats it as a normal video |
| File             | MP4 or MOV, up to 2 GB in PostMovo                                                     |
| Title            | 100 characters, without `<` or `>`                                                     |
| Description      | 5,000 characters, counted in bytes                                                     |

"Validate" in the prompt checks these before anything is queued.

## Frequently asked questions

### Can Claude upload videos to YouTube?

Not directly. Connected to PostMovo, it attaches a video from your media library to a post, and PostMovo uploads it to YouTube at the scheduled time, once you have approved it.

### Can Claude watch my Short and write the title?

Not in this setup. It sees the file name and the details of the file. Give it one line about the content, or paste the transcript.

### Is it free to schedule Shorts with Claude?

PostMovo is free for the first {{trial}} days, the connection included, and costs from {{essentials}} a month after that. Your Claude account has to allow custom connectors.

### Will the Shorts go out if my computer is off?

Yes. Once a Short is in the queue and you have approved it, PostMovo publishes it. Neither Claude nor your computer has to be on.
