Four open source social media schedulers are actively developed today and can run on your own server: Postiz, Mixpost, OpenPost and TryPost, with BrightBean Studio as a fifth, younger one. Many lists on this subject still name projects that nobody has touched for years, so this page also says which ones to skip.

We looked at the repositories on December 23, 2026: licence, last release, last change, and what you need to run each one. Our own position first: PostMovo is built on OpenPost and its source is public, but we offer it as a hosted service and do not have a packaged version for your own server. So PostMovo is not in the table.

## The maintained projects

| Project                                                                 | Licence  | Stars on GitHub | Last release                               |
| ----------------------------------------------------------------------- | -------- | --------------- | ------------------------------------------ |
| [Postiz](https://github.com/gitroomhq/postiz-app)                       | AGPL-3.0 | 44,370          | December 23, 2026                          |
| [Mixpost](https://github.com/inovector/mixpost)                         | AGPL-3.0 | 4,066           | December 18, 2026                          |
| [BrightBean Studio](https://github.com/brightbeanxyz/brightbean-studio) | AGPL-3.0 | 2,753           | No releases, last change December 17, 2026 |
| [TryPost](https://github.com/trypostit/trypost)                         | AGPL-3.0 | 1,732           | December 21, 2026                          |
| [OpenPost](https://github.com/getopenpost/openpost)                     | AGPL-3.0 | 1,249           | December 22, 2026                          |

Stars tell you how well known a project is. The date of the last release tells you more, because networks change their interfaces several times a year and a scheduler that is not updated stops working.

## What each one is good for

### Postiz

The largest project, with about 30 networks. The self-hosted version has all features, and you bring your own keys for AI functions.

- **Needs:** Docker with PostgreSQL, Redis and Temporal. The [supplied setup](https://docs.postiz.com/self-host/installation/docker-compose) also starts Elasticsearch. The documentation names 2 GB of memory and two processor cores.
- **Suits you if** you want many networks and can look after several services.

### Mixpost

A PHP application that has been around for years. The free Lite version is for one person and five networks: Facebook Pages, X, Mastodon, Bluesky and Pixelfed. Instagram, LinkedIn, TikTok, teams and approvals are in the Pro version, which costs [$299 once](https://mixpost.app/self-hosted) with a year of updates.

- **Needs:** PHP 8.3 or newer, MySQL and Redis, or Docker.
- **Suits you if** you know PHP hosting and prefer paying once to paying monthly.

### OpenPost

The project PostMovo is built on. One program contains the interface, the server and the workers, and PostgreSQL is the only database it needs. It covers publishing, a composer with a version per network, editors for pictures and video, and access for AI assistants over MCP.

- **Needs:** Docker, or the single program plus PostgreSQL.
- **Suits you if** you want few moving parts.

### TryPost

A younger project with 13 networks. The self-hosted version has no paid features, and the API and MCP server are included.

- **Needs:** Docker with PostgreSQL and Redis.
- **Suits you if** the networks you use are on its list and you like to follow a young project.

### BrightBean Studio

No paid version, about 11 networks. There are no numbered releases yet, so you follow the current state of the code.

- **Needs:** Docker with PostgreSQL.
- **Suits you if** you test before you rely on it.

## Projects to skip

These still show up in lists.

| Project                                                               | State                                             |
| --------------------------------------------------------------------- | ------------------------------------------------- |
| [Socioboard](https://github.com/Socioboard-developers/Socioboard-5.0) | Last release in 2019. Only security updates since |
| [Shoutify](https://github.com/TechSquidTV/Shoutify)                   | Archived, last change in 2022                     |
| [Bulkit.dev](https://github.com/questpie/bulkit.dev)                  | Archived in favour of a paid service              |

## The work nobody mentions: developer apps

Installing the software takes an evening. The larger part comes after it.

To publish to a network, a program needs a developer app that is registered there. A hosted service has done this for you. When you host yourself, you do it, for each network:

1. Create a developer account, sometimes with proof of a company.
2. Register an app and enter your server's address.
3. Copy the keys into your configuration.
4. For Meta, TikTok, YouTube, LinkedIn and Pinterest: apply for review. That usually means a privacy policy, a description of each permission and a video that shows the app in use.
5. Wait. Days are possible, weeks are common, and a refusal means starting again.

Until then you are in test mode. Depending on the network, only you can use the app, or posts stay private.

It is much easier with the open networks. **Bluesky, Mastodon, Discord, Telegram, Nostr and Pixelfed** need no review. If those are your networks, self-hosting is a pleasant weekend project.

**X** is its own case. It [charges for each post](https://docs.x.com/x-api/getting-started/pricing) through its interface, and when you host yourself the bill goes to you.

## What does self-hosting cost?

The licence is free. Count these:

| Item                            | Rough size                               |
| ------------------------------- | ---------------------------------------- |
| Server with 2 to 4 GB of memory | $5 to $25 a month                        |
| Storage for videos              | Grows with use                           |
| Backups                         | A few dollars, and a test that they work |
| Your time for updates           | 1 to 3 hours a month                     |
| App reviews                     | Several hours per network, once or more  |

If your time has a price, hosting is only cheaper with many accounts. The good reasons are others: control over your data, no dependence on a supplier, and the freedom to change the software.

## Self-hosted or hosted?

Host it yourself if

- your rules demand that data stays on your own servers
- you run other services already and one more is no burden
- you mainly use open networks
- you want to change or extend the software

Take a hosted service if

- you need Instagram, TikTok or LinkedIn this week
- nobody would notice at night that the server is down
- you want to post, not to maintain

Postiz, Mixpost, OpenPost and TryPost all have a hosted version as well, so you can begin there and move later. [PostMovo](/) is hosted too, with [a free plan for three channels](/pricing).

## Before you decide: a short test

1. Install the project on a test server and connect Bluesky or Mastodon.
2. Schedule a post with a picture and one with a video.
3. Restart the server while a post is waiting. Does it still go out?
4. Update to a new version. Read how a database change is handled.
5. Restore a backup to a second server.

A scheduler that passes steps 3 to 5 is one you can rely on.

## What the AGPL licence means for you

All five projects use the AGPL-3.0. In short: you may use, change and host the software, also for your business. If you change it and let other people use your version over a network, you have to offer them your source code. For using it inside your company without changes, there is nothing to do. For anything beyond that, ask someone who knows the law.

If you already run Postiz and want something else, read [Postiz alternatives](/blog/postiz-alternatives), with hosted tools included.

## Frequently asked questions

### What is the best open source social media scheduler?

Postiz has the most networks and the largest community. OpenPost needs the fewest services. Mixpost is a good choice for people at home in PHP.

### Is Postiz really free?

The self-hosted version is, with all features. The hosted version starts at $29 a month.

### Is there an open source alternative to Buffer and Hootsuite?

Yes, all five maintained projects on this page cover the core: composer, calendar, queue and several networks. Listening and ad management are missing.

### Can I schedule Instagram posts with a self-hosted tool?

Yes, but you need your own Meta app. For accounts that are not yours, Meta has to approve it first.

### Do I need to know how to program?

No, but you should be comfortable with Docker, a domain, certificates and backups.
