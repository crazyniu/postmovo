Five open source social media schedulers are maintained today: Postiz, Mixpost, BrightBean Studio, TryPost and OpenPost. Installing one takes an evening. Getting Instagram, TikTok and LinkedIn to accept it takes weeks, because you need your own developer app at each network. PostMovo is open source as well and runs hosted, with those approvals as our job, free for three channels.

We make PostMovo, which is built on OpenPost. We have no packaged version for your own server, so it stands beside the table and not in it.

## The maintained open source schedulers

We looked at the repositories on December 23, 2026.

| Project                                                                 | License  | Stars on GitHub | Last release                               |
| ----------------------------------------------------------------------- | -------- | --------------- | ------------------------------------------ |
| [Postiz](https://github.com/gitroomhq/postiz-app)                       | AGPL-3.0 | 44,370          | December 23, 2026                          |
| [Mixpost](https://github.com/inovector/mixpost)                         | AGPL-3.0 | 4,066           | December 18, 2026                          |
| [BrightBean Studio](https://github.com/brightbeanxyz/brightbean-studio) | AGPL-3.0 | 2,753           | No releases, last change December 17, 2026 |
| [TryPost](https://github.com/trypostit/trypost)                         | AGPL-3.0 | 1,732           | December 21, 2026                          |
| [OpenPost](https://github.com/getopenpost/openpost)                     | AGPL-3.0 | 1,249           | December 22, 2026                          |

The date of the last release tells you more than the stars. Networks change their interfaces several times a year, and a scheduler that is not updated stops working.

## The work nobody mentions: developer apps

Installing the software takes an evening. To publish to a network, a program also needs a developer app that is registered there. A hosted service has done this for you. When you host yourself, you do it, for each network:

1. Create a developer account, sometimes with proof of a company.
2. Register an app, enter your server's address and copy the keys into your configuration.
3. For Meta, TikTok, YouTube, LinkedIn and Pinterest, apply for review. That usually means a privacy policy, a description of each permission and a video of the app in use.
4. Wait. Days are possible, weeks are common, and a refusal means starting again. Until then, only you can use the app, or posts stay private.

It is much easier with networks that need no review: **Bluesky, Mastodon, Discord, Telegram, Nostr and Pixelfed**. **X** is its own case: it [charges for each post](https://docs.x.com/x-api/getting-started/pricing) through its interface, and the bill goes to you.

## Open source without the server: PostMovo

[PostMovo](/) has [its code on GitHub](https://github.com/crazyniu/postmovo) under the AGPL-3.0, so you can read what happens to your posts and your keys. The server, the backups, the updates and the review at each network are on our side.

|                                | On your own server              | PostMovo                                 |
| ------------------------------ | ------------------------------- | ---------------------------------------- |
| Until the first Instagram post | Days to weeks for Meta's review | Sign in and approve the access           |
| Server                         | $5 to $25 a month               | Included                                 |
| Updates when a network changes | You install them                | We do                                    |
| Up to 3 channels               | Server and your time            | Free                                     |
| 5 channels                     | Server and your time            | 5 x $6 = $30, or $25 with yearly billing |
| API, n8n, MCP                  | Depends on the project          | Every plan                               |

It takes ten minutes to find out whether this is enough for you:

1. Sign up, name the workspace and set its **Timezone**.
2. Choose **+** beside **Channels** and pick a network. Bluesky asks for an app password, Mastodon opens your own server's sign-in page, and YouTube and TikTok open theirs. You register no developer app.
3. Open the gear beside the channel's name and set its **Posting times**.
4. Choose **New**, write a post and choose **Add to Queue**. Put in next week's posts, up to ten per channel.
5. Open **Publish → Calendar** and look at the week.

{{status:instagram,facebook,linkedin,x}}

[Test a queue on three channels for free](https://app.postmovo.com/register)

PostMovo covers [27 networks](/channels), a comment inbox, statistics and, on Team, approvals. [Each channel after the tenth costs less](/pricing).

## What each project needs

### Postiz

About 30 networks. The self-hosted version has all features, and you bring your own keys for AI functions.

- **Needs:** Docker with PostgreSQL, Redis and Temporal. The [supplied setup](https://docs.postiz.com/self-host/installation/docker-compose) also starts Elasticsearch. The documentation names 2 GB of memory and two processor cores.
- **To plan for:** several services that have to run, be watched and be updated together.

### Mixpost

A PHP application. The free Lite version is for one person and five networks: Facebook Pages, X, Mastodon, Bluesky and Pixelfed. Instagram, LinkedIn, TikTok, teams and approvals are in the Pro version, which costs [$299 once](https://mixpost.app/self-hosted) with a year of updates.

- **Needs:** PHP 8.3 or newer, MySQL and Redis, or Docker.
- **To plan for:** the Pro license as soon as you need Instagram, LinkedIn or a second person.

### OpenPost

One program contains the interface, the server and the workers, and PostgreSQL is the only database it needs. It covers publishing, a composer with a version per network, editors for pictures and video, and access for AI assistants over MCP.

- **Needs:** Docker, or the single program plus PostgreSQL.
- **To plan for:** your own apps at each network, as with the others. PostMovo is built on this project.

### TryPost

A younger project with 13 networks. The self-hosted version has no paid features, and the API and MCP server are included.

- **Needs:** Docker with PostgreSQL and Redis.
- **To plan for:** a look at the list of networks before you start.

### BrightBean Studio

No paid version, about 11 networks. There are no numbered releases, so you follow the current state of the code.

- **Needs:** Docker with PostgreSQL.
- **To plan for:** a test of every update.

## Projects to skip

These still show up in lists.

| Project                                                               | State                                             |
| --------------------------------------------------------------------- | ------------------------------------------------- |
| [Socioboard](https://github.com/Socioboard-developers/Socioboard-5.0) | Last release in 2019. Only security updates since |
| [Shoutify](https://github.com/TechSquidTV/Shoutify)                   | Archived, last change in 2022                     |
| [Bulkit.dev](https://github.com/questpie/bulkit.dev)                  | Archived in favor of a paid service               |

## What does self-hosting cost?

| Item                            | Rough size                               |
| ------------------------------- | ---------------------------------------- |
| Server with 2 to 4 GB of memory | $5 to $25 a month                        |
| Storage for videos              | Grows with use                           |
| Backups                         | A few dollars, and a test that they work |
| Your time for updates           | 1 to 3 hours a month                     |
| App reviews                     | Several hours per network, once or more  |

If your time has a price, two hours a month cost more than PostMovo's five channels. Run your own server if a rule in your company asks for it or if you want to change the software, and not to save money. All five projects use the AGPL-3.0. In short, you may use, change and host the software for your business. If other people use your changed version over a network, you have to offer them its source code.

## Test a project before you rely on it

1. Install it on a test server and connect Bluesky or Mastodon.
2. Schedule a post with a picture and one with a video.
3. Restart the server while a post is waiting. Does it still go out?
4. Update to a new version. Read how a database change is handled.
5. Restore a backup to a second server.

If you already run Postiz and are tired of it, [Postiz alternatives](/blog/postiz-alternatives) compares it with PostMovo.

## Frequently asked questions

### What is the best open source social media scheduler?

Without a server, we recommend our own, PostMovo: open source, hosted, free for three channels. For your own server, compare the five projects by the services they need and the date of the last release.

### Is Postiz really free?

The self-hosted version is, with all features. The hosted version starts at $29 a month.

### Is there an open source alternative to Buffer and Hootsuite?

Yes. PostMovo is one you can use at once, with a queue, a calendar, comments and statistics. The five projects on this page cover the core on a server of your own.

### Can I schedule Instagram posts with a self-hosted tool?

Yes, but you need your own Meta app. For accounts that are not yours, Meta has to approve it first.

### Do I need to know how to program?

No, but you should be comfortable with Docker, a domain, certificates and backups.
