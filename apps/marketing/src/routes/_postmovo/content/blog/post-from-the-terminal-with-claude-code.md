Claude Code can write and schedule your social media posts from the terminal: it reads your changelog or a merged pull request and saves a draft for each channel in PostMovo. You add one MCP server with one command, sign in once, and stay in the repository while the announcement gets written.

## Add PostMovo to Claude Code

You need Claude Code, a PostMovo account and one connected channel. Channels are connected in the browser, with **New connection** on the **Connections** page. For a developer product, [Discord](/channels/discord), [Bluesky](/channels/bluesky), Mastodon, Telegram and DEV are good first choices, and all are open.

1. Run the command below. `--scope user` makes the server available in all your projects.
2. Start Claude Code, run `/mcp`, choose `postmovo` and approve the access in the browser. If you have several workspaces, pick the one for this product.
3. Ask for something that changes nothing.

```sh
claude mcp add --transport http --scope user postmovo https://mcp.postmovo.com
```

```text
List my PostMovo workspaces and the connected channels of each.
Do not change anything.
```

If the sign-in has expired later, run `/mcp` again and reconnect. If two servers have the same name, run `claude mcp remove postmovo` and add it again.

## From the changelog to a draft

A changelog is written for people who use your product. A post is for people who might. Let Claude Code translate, and hold it to the file:

```text
Read the newest section of CHANGELOG.md.
Pick the one change a user would notice most. Create one PostMovo
draft with a version for my Discord channel and one for Mastodon:
what changed and what it saves them, in plain words, without version
numbers or internal names. Claim nothing the changelog does not say.
Stop after creating the draft.
```

Say the newest entry reads like this:

```text
- Import: validate all rows before the transaction starts (#412)
```

The useful post is not "We improved import validation". It is closer to this:

```text
Importing a CSV with one bad row used to stop halfway.
Now every row is checked before anything is saved, and you get
the full list of what to fix.
```

Open **Posts → All posts** in PostMovo, status **Draft**, and read it there, or ask Claude Code to print the draft. When it is right:

```text
Validate that draft. If it passes, add it to the queue and tell me
when each channel will publish it.
```

The queue uses the posting times you set for each channel, so a merge at two in the morning does not become a post at two in the morning.

[Draft a post from your changelog for free](https://app.postmovo.com/register)

## From a merged pull request

For smaller updates the pull request is the better source. With the GitHub CLI installed, Claude Code reads the description and the changed files first:

```text
Use gh to read pull request 214: title, description, changed files.
If it changes something a user would notice, create one short draft
about it for my Discord channel in PostMovo.
If it is internal, or still behind a flag, say so and do nothing.
```

Keep the last sentence. Not every merge deserves a post, and an agent that is told to post will always find something to say.

## Put the rules in CLAUDE.md

Claude Code reads `CLAUDE.md` at the start of a session. These lines save you from repeating yourself, and they hold for everyone on the project:

```text
## Social media posts (PostMovo)

- Workspace: acme. Channels: Discord, Mastodon, Bluesky.
- Use facts from CHANGELOG.md, merged pull requests and docs/ only.
- Say what a user can do now. No version numbers, branch names,
  ticket numbers or file names.
- Never write "faster" or "better" without a measured number.
- Create drafts. Schedule, publish, delete or reply to comments only
  when I ask for that exact action.
- Validate a draft before you queue it, and show me the result.
- After each change, read the post again and report it by channel.
```

## Read it before it goes out

Your own code is a good source and no guarantee. Look for these four:

- **Claims without proof,** such as "faster" when nobody measured.
- **Features nobody can use yet,** because the flag is still off.
- **Words from inside,** like service names or ticket numbers.
- **The wrong audience.** Members of your Discord server know the product. Readers on Bluesky may not.

## When it should run without you

Talking to Claude Code fits work that needs judgment. For the step that is the same at every release, use [the `postmovo` command](https://postmovo.com/docs/automate/cli) in CI. Put this GitHub Actions job into the workflow that runs on your release. It saves a draft, and a person still reads it:

```yaml
jobs:
  announce:
    runs-on: ubuntu-latest
    env:
      POSTMOVO_WORKSPACE: ${{ vars.POSTMOVO_WORKSPACE_ID }}
      POSTMOVO_TOKEN: ${{ secrets.POSTMOVO_API_KEY }}
    steps:
      - run: curl -fsSL https://postmovo.com/install.sh | sh
      - run: |
          postmovo --json post create \
            --content "Release ${{ github.ref_name }} is out." \
            --accounts discord \
            --schedule draft
```

The key comes from **API keys → Create key**. Choose the permission **CLI and automation**, leave **Access to all workspaces** off and set an expiration date. [Every plan](/pricing) includes API keys. For your own program there is [the REST API](/blog/social-media-api-schedule-posts-with-one-request), and for a visual flow [the n8n node](/blog/automate-social-media-with-n8n).

## Frequently asked questions

### Can Claude Code post to social media?

Yes, with an MCP server that holds your accounts. With PostMovo's server it creates drafts, adds them to a queue, schedules them and reads the results.

### Do I need an API key?

Not for Claude Code. You sign in through the browser. An API key is only for scripts, CI jobs and tools without a sign-in page.

### Does it work in Cursor, Codex or Gemini CLI?

Yes, with the same address and a slightly different setup: [Cursor](/agents/cursor), [Codex](/agents/codex), [Gemini CLI](/agents/gemini-cli).

### Can I use it for free?

PostMovo is free for the first {{trial}} days, the MCP server included, and costs from {{essentials}} a month after that. Claude Code itself runs on your own Claude account.

### Can the agent publish by accident?

Creating a post never publishes it. Publishing at once needs a second confirmation call, and Claude Code asks you before it runs a tool unless you have allowed that tool.
