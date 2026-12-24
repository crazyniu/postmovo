Claude can write the titles and descriptions for a week of YouTube Shorts and save them as drafts, once it is connected to a scheduler that holds your channel. Upload the finished clips to PostMovo, tell Claude in one line what each clip shows, and it prepares five drafts. You check each one and put it into the queue yourself.

## What you do and what Claude does

| Step                                                 | Who                          |
| ---------------------------------------------------- | ---------------------------- |
| Film, edit and export the clips                      | You                          |
| Upload them to the media library                     | You                          |
| Write titles and descriptions, attach the right clip | Claude                       |
| Watch each draft once and correct it                 | You                          |
| Approve it: add it to the queue or set a time        | You, in PostMovo             |
| Upload to YouTube at the set time                    | PostMovo, with Claude closed |

The approval is always yours. YouTube's rules ask for a person's consent to every upload, so PostMovo lets an assistant prepare YouTube posts and leaves the queue to you.

Claude does not watch your clips. It works from the file name and from what you tell it, which is why one line per clip decides how good the titles are.

## Set it up once

1. Sign up for PostMovo, choose **+** beside **Channels**, pick [YouTube](/channels/youtube) and sign in with the Google account that manages the channel.
2. Open the gear beside the channel's name and set its posting times, for example weekdays at 17:00 in your viewers' time zone.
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

## Read the drafts, then approve each one

Open **Publish › Drafts** in PostMovo and look at each one. It takes a few minutes, and four things can be wrong:

- **The clip.** Play it. Does it match the title?
- **The promise.** Does the clip keep what the title says?
- **Made-up facts.** A price, a number or a result you never mentioned.
- **The settings under the text.** Privacy, playlist, and whether the video is made for kids.

Correct a draft by hand or tell Claude what to change. Before you approve anything, let it check the limits:

```text
Validate the five drafts and tell me what is wrong with any that
would not pass. Do not change anything.
```

Then open the first draft, choose **Edit** and **Add to Queue**, and go on with the next. Each Short takes the channel's next free posting time. With one time per weekday, five drafts fill Monday to Friday. For an hour of your own, choose **Custom time** instead.

{{status:tiktok,instagram}}

[Queue your next five Shorts for free](https://app.postmovo.com/register)

The Free plan holds 10 scheduled posts per channel, which is two weeks of a Short every weekday. PostMovo starts the upload at the scheduled time, and YouTube then needs a moment to process the file.

## Send the same clip to TikTok and Instagram

If you connect [TikTok](/channels/tiktok) and [Instagram](/channels/instagram) as well, ask for a second set:

```text
Take the same five clips and create one draft each for my TikTok and
Instagram channels, with a caption of its own for each channel.
```

The same file becomes a TikTok and a Reel. Look at the caption on each channel's tab before it goes out, because YouTube needs a title and the other two a first line. This second set Claude may also queue for you, once you say so.

## Let the numbers write the next batch

After two or three weeks, start with a look back. YouTube's numbers stay in PostMovo and Claude does not see them, so open [Insights](/features/insights), choose the YouTube channel and sort the posts by views. Then ask Claude about the titles:

```text
These three of my Shorts titles did best this month: [paste].
These three did worst: [paste]. What do the best ones have in
common? Say how sure you can be with this few videos.
Do not create anything yet.
```

Use the answer for the next batch, and change only one thing at a time: the topic, the title style or the hour. [More views on Shorts](/blog/how-to-get-more-views-on-youtube-shorts) explains which numbers matter.

The weekly routine is then short: export, upload, paste the five lines, read five drafts, add each to the queue. If you would rather do it without an assistant, [Studio and the composer](/blog/how-to-schedule-youtube-videos-and-shorts) work as well.

## What stops an upload

| Rule             | Limit                                                                                  |
| ---------------- | -------------------------------------------------------------------------------------- |
| Length and shape | Up to three minutes, vertical or square. Otherwise YouTube treats it as a normal video |
| File             | MP4 or MOV, up to 2 GB in PostMovo                                                     |
| Title            | 100 characters, without `<` or `>`                                                     |
| Description      | 5,000 characters, counted in bytes                                                     |

"Validate" in the prompt checks these before you queue anything.

## Frequently asked questions

### Can Claude upload videos to YouTube?

No. Connected to PostMovo, it prepares the draft with title, description and video. You approve each one in PostMovo, and PostMovo uploads it to YouTube at the time you chose.

### Why can't Claude add the Shorts to the queue itself?

YouTube's rules ask for a person's approval of every upload. PostMovo therefore refuses to schedule or publish a YouTube post for any assistant or API key. On other networks Claude can schedule when you ask it to.

### Can Claude watch my Short and write the title?

Not in this setup. It sees the file name and the details of the file. Give it one line about the content, or paste the transcript.

### Is it free to plan Shorts with Claude?

PostMovo's Free plan includes the connection, three channels and 10 scheduled posts per channel. Your Claude account has to allow custom connectors.

### Will the Shorts go out if my computer is off?

Yes. Once you have added a Short to the queue, PostMovo publishes it. Neither Claude nor your computer has to be on.
