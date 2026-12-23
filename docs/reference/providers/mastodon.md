# Mastodon

This page is for operators configuring Mastodon and users connecting a custom or preconfigured instance.

Mastodon can be connected in two ways:

- **Custom instance from the Accounts screen:** enter a public instance such as `mastodon.social`. OpenPost registers an app with that instance, encrypts the client secret, and reuses it for later connections.
- **Preconfigured instances:** operators can still pin known instance app credentials with `MASTODON_SERVERS` or `OPENPOST_PROVIDER_APPS`.

## What you need

- For custom instances: no static env entry is required, but the instance must be public HTTPS and allow app registration.
- For preconfigured instances: one Mastodon app per instance and either `MASTODON_SERVERS` JSON or `OPENPOST_PROVIDER_APPS`.
- Redirect URI: `urn:ietf:wg:oauth:2.0:oob` by default.

## Custom instance flow

1. Open **Accounts**.
2. Choose **Mastodon / Custom instance**.
3. Enter an instance host or URL.
4. Authorize OpenPost on that instance.
5. Paste the authorization code into the OpenPost callback page.

OpenPost rejects custom Mastodon hosts that resolve to private, loopback, link-local, multicast, or otherwise local addresses.

## Example preconfigured instance

```sh
MASTODON_SERVERS='[
  {
    "name": "Personal",
    "client_id": "xxx",
    "client_secret": "yyy",
    "instance_url": "https://mastodon.social"
  }
]'
```

## Your own app on one server

Use `MASTODON_SERVERS` or `OPENPOST_PROVIDER_APPS` when a server does not allow dynamic app registration, or when you want OpenPost to use credentials you already created there.

## Multiple instances

```sh
MASTODON_SERVERS='[
  {
    "name": "Personal",
    "client_id": "abc",
    "client_secret": "def",
    "instance_url": "https://mastodon.social"
  },
  {
    "name": "Work",
    "client_id": "ghi",
    "client_secret": "jkl",
    "instance_url": "https://fosstodon.org"
  }
]'
```

## Analytics

Analytics is an optional feature per connected Mastodon account. It starts off for a new account. Enable it after connection or in Account details. OpenPost collects follower, following, and post totals from the connected instance and favourites, replies, and reblogs for published posts and thread segments when enabled. Instance software and policy determine which counters are returned. Disabling Analytics stops future Mastodon analytics collection without deleting stored metrics or revoking authorization.

## Comments

Comments and replies is an optional feature per connected Mastodon account. It starts off for a new account. Enable it after connection or in Account details.

OpenPost can list replies, send replies, favourite or unfavourite replies, and delete replies posted by the connected account when enabled. Disabling it stops future Mastodon comment collection and reply actions without deleting stored replies or revoking authorization.

Availability depends on provider support, required scopes, and plan access as distinct facts.

## Notes

- The current backend config default for `MASTODON_REDIRECT_URI` is `urn:ietf:wg:oauth:2.0:oob`, which shows people a code to paste. Set it, or `OPENPOST_MASTODON_REDIRECT_URI`, to `https://your-domain.com/api/v1/accounts/mastodon/callback` to bring them back by themselves. Servers registered before the change are registered again.
- OpenPost may show the config `name` in the UI, but the persisted provider identity is the full `instance_url`.
- The stored `instance_url` needs to stay consistent with the configured provider entry.
