There is no official Instagram MCP server for normal posts. Meta runs one for ads only. To let Claude or ChatGPT publish to Instagram, connect them to a scheduler that is allowed to: with PostMovo you paste one address, sign in, and the assistant can write posts, Reels, carousels and Stories, plan them and read their numbers. It is part of every plan.

## What exists, as of December 2026

| Kind of server                                                                                                                           | What an assistant can do                                              | What to know                                                                       |
| ---------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| [Meta's ads server](https://developers.facebook.com/documentation/ads-commerce/ads-ai-connectors/ads-mcp-server/ads-mcp-server-overview) | Create and edit campaigns, read ad reports                            | Made by Meta. Its overview names no normal posts                                   |
| **[PostMovo](/mcp)**                                                                                                                     | Draft, schedule and publish posts, answer comments, read your numbers | We make it. A web address, a sign-in, no code. Instagram and 26 other networks     |
| Projects on GitHub                                                                                                                       | Depends on the project                                                | You run it yourself, with your own Meta app and access key. Check who maintains it |
| Servers that sign in as you                                                                                                              | Often everything the app can do                                       | They use your password instead of Meta's interface. That can cost you the account  |

The last row deserves a warning. If a server asks for your Instagram **password**, stop. An honest one sends you to Instagram's own sign-in page.

## Connect Claude to Instagram

1. Sign up for PostMovo, open **Connections**, choose **New connection**, then **Connect** beside [Instagram](/channels/instagram). It has to be a Business or Creator account, which is a free switch in the app.
2. In Claude, open **Customize › Connectors** and choose **Add custom connector**.
3. Paste the address below, and leave the client ID and the secret empty.
4. Choose **Connect**, sign in to PostMovo, read what Claude will be able to do and choose **Allow access**.
5. Start a chat, turn PostMovo on and ask: "Show me what is planned for Instagram this week."

```text
https://mcp.postmovo.com
```

{{status:instagram}}

[Connect Claude to your Instagram for free](https://app.postmovo.com/register)

In **Claude Code** it is one line:

```text
claude mcp add --transport http --scope user postmovo https://mcp.postmovo.com
```

ChatGPT, Cursor, Gemini CLI and others take the same address. [The clicks for each assistant](/agents).

## Three requests to begin with

### A carousel from an article

```text
Here is my article: [paste]. Make an Instagram carousel plan with
six slides: one sentence per slide, the first one is the hook.
Write the caption, up to 100 words, with three hashtags.
Save the caption as an Instagram draft in PostMovo and stop.
I add the pictures myself.
```

Claude does not draw the slides here. You make them in your design tool, add them to the draft and choose the time.

### A week of posts from your photos

Upload the photos to the **Media library** in PostMovo first, and give the files clear names such as "rye-bread-shelf.jpg".

```text
Look at the pictures I uploaded today. Suggest four Instagram posts
for next week, one picture each. Show me the captions in a list.
Do not create anything yet.
```

When you like them:

```text
Create posts 1, 2 and 4 as drafts with their pictures. Validate them
and tell me what Instagram would refuse.
```

### What worked, and why

```text
Read the results of my Instagram posts from the last 30 days.
Which three had the most saves and shares for their views? What do
they have in common? Say how many posts this is based on.
```

The numbers cover the posts you published with PostMovo. In the first weeks there are few of them, so treat the answer as a hint.

## What an assistant can do on Instagram, and what not

| Task                                                    | Possible? | Note                                                         |
| ------------------------------------------------------- | --------- | ------------------------------------------------------------ |
| Post a picture, a carousel of up to 20, a Reel, a Story | Yes       | The file comes from your Media library or a web address      |
| Set a first comment, up to three collaborators, a cover | Yes       | As in the composer                                           |
| Plan for a date or fill the queue                       | Yes       | PostMovo publishes, also when the chat is closed             |
| Read and answer comments                                | Yes       | Let it suggest answers, and send them yourself               |
| Add music from Instagram's library, polls or stickers   | No        | They exist only in the app                                   |
| Send direct messages to strangers                       | No        | And you should not want it: this is how accounts get blocked |
| Follow, like or collect other people's data             | No        | Not part of Meta's interface for publishing                  |

Every tool that publishes through Meta has the same daily limit. [Meta's page](https://developers.facebook.com/docs/instagram-platform/content-publishing/) says 100 posts in 24 hours in one place and 50 in another. A person who reads what goes out never gets near either number.

## Keep control

- **Ask for drafts.** Creating a post in PostMovo never publishes it. The word "schedule" is a different request.
- **Publishing at once needs a second yes.** The assistant has to confirm it before anything goes out.
- **Check facts, prices and names.** A smooth sentence can still be wrong.
- **See what it did.** **Post details** names the assistant that made a post.
- **End it with one button.** **Disconnect** under **Settings → Integrations** takes the access away. Your posts stay.
- **Never let it read and act at once.** Comments are written by strangers and can contain orders meant for your assistant. Use one chat to read them and another one to post.

If several people work on the account, the Team plan can [ask for approval](/features/collaborate) before every post, whoever wrote it.

## If it does not work

- **"I cannot access Instagram":** PostMovo is not turned on in this chat. Open the connector controls and switch it on.
- **No Instagram channel in the list:** the account is not connected yet, or it is a personal account. The assistant cannot connect it for you.
- **The picture is refused:** the shape is outside 4:5 to 1.91:1. [All reasons and fixes](/blog/instagram-scheduled-post-not-posting).
- **The assistant plans at the wrong hour:** name the time zone, or set the **Timezone** of the workspace.

## Frequently asked questions

### Does Claude have an Instagram connector?

Not one made by Instagram. You add one through a scheduler: with PostMovo, Claude can draft, plan and publish Instagram posts and read their numbers.

### Is there an official Instagram MCP server?

Not for normal posts, as of December 2026. Meta's own server is for ads.

### Is an Instagram MCP server free?

PostMovo's costs nothing extra: it is part of every plan, and the first {{trial}} days are free. Whether you can add a custom connector also depends on your Claude or ChatGPT account.

### Is it allowed to post to Instagram with AI?

Yes, through Meta's interface and with a professional account. Realistic pictures or videos made with AI may need Instagram's label, so check its rules for what you publish.

### Can ChatGPT post to Instagram?

Yes, in the same way. [The steps for ChatGPT](/blog/schedule-social-media-posts-with-chatgpt).
