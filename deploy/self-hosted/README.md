# Run PostMovo on your own server

Self-hosting is in preparation; there is no published image yet.

One container with everything in it: the app, the job runner and the PostgreSQL database. It is made for one person. The first account you create is yours, and sign-up closes after it.

The hosted service at [postmovo.com](https://postmovo.com) connects channels through PostMovo's own approved apps. A server of your own posts through apps you register at each network.

## What you need

- A server with Docker and Docker Compose, 1 GB of free memory and space for your media. The image runs on `amd64` and `arm64`.
- For most networks: a domain with HTTPS.

## Install

```bash
mkdir postmovo && cd postmovo
curl -fsSLO https://raw.githubusercontent.com/crazyniu/postmovo/dev/postmovo-brand/deploy/self-hosted/docker-compose.yml
curl -fsSL https://raw.githubusercontent.com/crazyniu/postmovo/dev/postmovo-brand/deploy/self-hosted/.env.example -o .env
```

Set `OPENPOST_APP_URL` in `.env` to the address you will open, then start it:

```bash
docker compose up -d
```

Open the address and create your account. The server makes its own secret keys on the first start.

## Connect channels

Some channels work at once: Bluesky, Mastodon, Discord with a webhook address and others listed in `.env`. For the rest, create an app in the network's developer console, enter its callback address there and put its keys in `.env`:

```text
https://social.example.com/api/v1/accounts/<network>/callback
```

Run `docker compose up -d` again after a change. A network with only some of its keys stays off; `docker compose logs postmovo` names the missing one. The [provider guides](../../docs/reference/providers/index.md) describe each network's app and permissions.

## HTTPS

Put a reverse proxy in front, for example Caddy:

```text
social.example.com {
  reverse_proxy localhost:8080
}
```

Set `OPENPOST_APP_URL=https://social.example.com` and `OPENPOST_TRUSTED_PROXY_CIDRS` to the network the proxy connects from. More in the [reverse proxy guide](../../docs/reference/installation/reverse-proxy.md).

## Back up

Everything is in one volume. The database must be stopped while it is copied:

```bash
docker compose stop
docker compose run --rm --no-deps --entrypoint tar -v "$PWD:/backup" postmovo -czf /backup/postmovo-backup.tar.gz -C /data .
docker compose up -d
```

Keep `postmovo-backup.tar.gz` and `.env` somewhere safe and private: the file holds your posts, your media, the sign-ins of your channels and the key that opens them.

## Restore or move

On a new server with the same `docker-compose.yml` and `.env`, before the first start:

```bash
docker compose run --rm --no-deps --entrypoint tar -v "$PWD:/backup" postmovo -xzf /backup/postmovo-backup.tar.gz -C /data
docker compose up -d
```

If the address changes, change `OPENPOST_APP_URL` and the callback address in each network's app too.

## Update

Make a backup first, then:

```bash
docker compose pull
docker compose up -d
```

The database is brought up to date on the start. To stay on one version, set `POSTMOVO_VERSION` in `.env` to a commit's tag from the [image list](https://github.com/crazyniu/postmovo/pkgs/container/postmovo). Going back to an older version needs the backup made before the update.

## Forgotten password

Fill in the mail settings in `.env` and use the link on the sign-in page.
