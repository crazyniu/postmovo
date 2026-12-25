If a scheduled Instagram post did not go out, the cause is usually one of five: the connection to the account was lost, the file has the wrong shape or format, the account may not publish at the moment, a daily limit is reached, or the post was planned somewhere else. Find the error message first, because each cause has another fix. In PostMovo it stands beside the failed post, with a **Retry** button.

## Find the message first

| Where you planned it | Where a failed post shows up                                                                     |
| -------------------- | ------------------------------------------------------------------------------------------------ |
| Instagram app        | Profile, menu, **Scheduled content**. Also look in your drafts                                   |
| Meta Business Suite  | **Planner**, in the list or on the day itself                                                    |
| PostMovo             | In **Posts**, status **Failed**, with Instagram's reason. An email and a notification go out too |
| Another tool         | In its list of failed posts                                                                      |

If the post is in none of them, it may be waiting in another list. The Instagram app does not show what was planned in Business Suite, and the other way round. [All the places to look](/blog/where-to-find-scheduled-posts).

## What the message means, and what to do

| What you see or suspect                              | Likely cause                                                 | Fix                                                      |
| ---------------------------------------------------- | ------------------------------------------------------------ | -------------------------------------------------------- |
| "Permission", "disconnected", "session expired"      | New password, a changed role on the Page, access was removed | Connect the account again and accept every permission    |
| "Aspect ratio", "media type", "format not supported" | The file does not meet the rules                             | See the table of limits further down                     |
| "Restricted", "action blocked"                       | Instagram limits the account for some time                   | Wait a day or two, post once by hand, then connect again |
| "Limit reached"                                      | Too many posts in 24 hours                                   | Move the rest to the next day                            |
| "Cannot be tagged", "collaborator"                   | A private account, or one that does not allow it             | Remove the tag, or ask the person to change the setting  |
| "Try again later", no other reason                   | A problem on Instagram's side                                | Send it again after an hour                              |
| The schedule switch is missing                       | Private account, old app, or a post type that is not allowed | Make the account public, update the app                  |

## How PostMovo catches it before you do

Many of these errors are known before the planned hour. A scheduler can say so in time.

1. Open **Connections**, choose **New connection**, then **Connect** beside [Instagram](/channels/instagram), with a Business or Creator account.
2. Choose **Create post** and build it. While you write, PostMovo checks the length, the number of files, their type and the settings. The Instagram row says what is missing.
3. Choose **Queue** under **When to post**. If PostMovo loses access to the account, a red line above every page says so. Choose **Reconnect** under **Connections**.
4. If Instagram is only busy for a moment, PostMovo tries again by itself.
5. If a post really fails, you get an email at once. Find the post under **Posts** with the status **Failed**. Choose **Retry**, or **Edit and retry** to correct it: only the failed channel is sent again, not the ones that worked.

{{status:instagram}}

[Schedule your Instagram posts with a safety net](https://app.postmovo.com/register)

The emails are part of [every plan](/pricing). What no tool can prevent: a restricted account, or a file that Instagram refuses for its content.

## The limits a file has to meet

These come from [Meta's page for publishing tools](https://developers.facebook.com/docs/instagram-platform/instagram-graph-api/reference/ig-user/media/) and hold for every scheduler, ours too.

|        | Photo in the feed      | Reel                               |
| ------ | ---------------------- | ---------------------------------- |
| Shape  | Between 4:5 and 1.91:1 | 9:16 recommended                   |
| File   | JPEG, up to 8 MB       | MP4 or MOV, video in H.264 or HEVC |
| Length |                        | At least 3 seconds                 |
| Frames |                        | 23 to 60 a second                  |
| Sound  |                        | AAC, up to 48 kHz                  |

Two shapes are refused again and again:

- **A photo in 9:16 or 3:4 in the feed.** A phone takes pictures in 3:4, which is a little too tall. Crop to 4:5 or 1:1.
- **A screenshot.** It is taller than 4:5 nearly every time.

With video, the usual suspect is an export with a very high bitrate or in HDR. Export again as MP4, H.264, 1080 by 1920, 30 frames a second. That file goes through nearly everywhere.

## When the account is the problem

**It is not a professional account.** Tools can publish only to Business and Creator accounts. Switching is free and takes a minute in the app's settings.

**The Page asks for a confirmation.** Some Facebook Pages need [Page Publishing Authorization](https://developers.facebook.com/docs/instagram-platform/content-publishing/), a check of who is behind the Page. Until it is done, nothing can be published to the connected Instagram account from outside. Meta says that tools cannot see this in advance, so look in the Page's settings if everything else is right.

**The password was changed.** A new password can end the access of the tools you connected. Connect them again.

**You posted a lot.** The app takes [25 scheduled posts a day, up to 30 days ahead](https://help.instagram.com/439971288310029). For tools, Meta's own page names two numbers, 100 in one place and 50 in another, counted over the last 24 hours. Below 50 you are safe with both.

## Send it again without posting it twice

1. Open the profile in a browser and look whether the post is there after all. Now and then a tool reports an error although Instagram has published.
2. Correct the cause from the table. The same file sent again gives the same answer.
3. Send it, or give it a new time today. A post about "tonight" is worth nothing tomorrow, so read the text once more.
4. Move the next post if the two would now stand on top of each other.

## Five minutes that prevent the next one

- **Crop pictures to 4:5 when you edit them,** not when you schedule.
- **Schedule a test post** after every change of password or role, ten minutes ahead.
- **Upload long videos the day before.** Instagram has to process them.
- **Keep a gap of an hour** between two posts, so that a late one does not collide with the next.
- **Look at the first post of the day** on your phone. If it is there, the rest of the day usually works.

## Frequently asked questions

### Why is my scheduled Instagram post not posting?

Usually because the account is no longer connected to the tool, or the file has a shape or format Instagram does not take. The message beside the failed post says which.

### Why can't I see the option to schedule on Instagram?

The account is private, the app is old, or the post is of a kind the app does not schedule, such as a collab post or a paid partnership. [What can be scheduled](/blog/how-to-schedule-instagram-posts-and-reels).

### Do scheduled Instagram posts fail if my phone is off?

No. The post waits with Instagram or with your scheduler and not on your phone. Only a post that a tool sends as a reminder needs you and the phone.

### Can I schedule a Reel with music?

Music from Instagram's library can be added only in the app. A file with the sound already in it can be scheduled, as long as you have the right to use the sound.

### Will Instagram punish me for a failed post?

We know of no such rule. A failed post was never published, so nobody saw it. Correct it and send it again.
