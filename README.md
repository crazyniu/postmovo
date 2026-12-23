<p align="center">
  <a href="https://postmovo.com">
    <img src="./assets/brand/postmovo/icon-512.png" alt="PostMovo" width="96" height="96">
  </a>
</p>

<h1 align="center">PostMovo</h1>

<p align="center">
  Schedule posts and videos to all your social accounts from one place,<br>
  or let your AI assistant do it for you.
</p>

**[Use PostMovo online](https://postmovo.com)** or [run it on your own server](./deploy/self-hosted/README.md) with Docker.

## What you can do

- **Connect your channels.** Connect YouTube, Discord, Bluesky, Mastodon, Tumblr, WordPress and [more networks](https://postmovo.com/channels), several accounts per network. You never register a developer app: PostMovo connects through its own apps.
- **Write once, adjust per channel.** Give each account its own text, media and required platform settings, and preview the result.
- **Queue, schedule or publish now.** Add posts to each channel's queue, pick a time, or publish right away. See them on a calendar.
- **See every result.** Drafts, scheduled, published and failed posts stay visible. Retry a failed channel without posting the others twice.
- **Post from your AI assistant.** Connect Claude, ChatGPT or another MCP client, and ask it to draft, schedule and check posts. Developers can use the REST API.
- **Work as a team.** Invite teammates, give them roles, and approve posts before they go out.
- **Track results.** See how your channels and posts perform.

Instagram, Facebook, TikTok and other networks open as each one approves our app.

## Run it on your own server

One container with the app and its database, and one `.env` file for everything you can set. You post through your own apps at the networks. See the [self-hosting guide](./deploy/self-hosted/README.md).

## Develop

PostMovo is a Go server with a SvelteKit interface, built into one binary, on PostgreSQL 17.

```bash
git clone https://github.com/crazyniu/postmovo.git
cd postmovo
bun dev
```

Open the URL printed after `OpenPost ready`. See the [contributing guide](./.github/CONTRIBUTING.md) for setup and tests, and the [fork conventions](./docs/development/postmovo-fork.md) for how this repository works.

## Based on OpenPost

PostMovo is built on [OpenPost](https://github.com/getopenpost/openpost) by Rodrigo Dias, and keeps its AGPL license. Thank you to OpenPost and its contributors.

## License and security

PostMovo uses the [AGPL-3.0-only license](./LICENSE). See the [third-party notices](./licenses/README.md) for dependency licenses and attribution. Report vulnerabilities privately through the [security policy](./.github/SECURITY.md).
