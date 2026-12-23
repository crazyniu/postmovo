# Provider Applications

This page is for operators configuring provider OAuth applications.

A provider application identifies the OpenPost installation to a social network during OAuth. It is instance configuration, not a user's connected social-account token and not an OpenPost API or CLI token.

OpenPost manages encrypted provider-application rows for `x`, `mastodon`, `linkedin`, `threads`, `facebook`, `instagram`, `tiktok`, `youtube`, `pinterest`, `telegram`, `googlebusiness`, and Discord bot mode. Bluesky app passwords and Discord incoming webhooks remain user-owned connection modes, so the administrator API rejects those credential shapes.

A configured provider application is not a public availability claim. Pinterest, Google Business, and Telegram bot mode remain hidden or blocked for public Hosted use until their exact approval, scope, policy, runtime-control, and current live-certification evidence passes. Discord bot accounts use the normal configured-account readiness path. Existing Discord incoming-webhook connections use a separate mode and remain supported.

## Ownership

Provider console access, app review, callback registration, and the client credentials belong to the operator of the OpenPost instance.

| Deployment              | Responsible party                                                                                                                                                                                      | Recommended credential source                                                                         |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------- |
| OpenPost Hosted service | The service operator owns the production provider projects, approvals, callbacks, and deployment secrets. Workspace users and workspace administrators do not provide the shared provider application. | Deployment secret storage exposed through legacy provider variables or `OPENPOST_PROVIDER_APPS_FILE`. |
| Self-hosted instance    | The self-hosted operator owns each provider project and keeps its keys in the deployment.                                                                                                              | Deployment secret storage: `OPENPOST_PROVIDER_APPS` or `OPENPOST_PROVIDER_APPS_FILE`.                 |

For [Zernio publishing](environment-variables.md#zernio-publishing), an instance admin with workspace admin access sets one workspace key in **Accounts** or the server environment, chooses a profile and enables networks. Members with permission to connect accounts can sign in to enabled networks through Zernio without a separate provider app in OpenPost. OpenPost builds the return URL from `OPENPOST_APP_URL`. Members cannot supply a redirect URL.

## Where to configure an app

Set provider apps in the deployment: the legacy variables, `OPENPOST_PROVIDER_APPS`, or the file named by `OPENPOST_PROVIDER_APPS_FILE`. The app has no screen for them. Every listed provider takes one app, except Mastodon, which takes one per server through `instance_url`.

## Source precedence

OpenPost builds the effective adapter registry during server startup. For the same provider identity, the order from highest to lowest precedence is:

1. Operator-owned provider configuration from legacy variables or `OPENPOST_PROVIDER_APPS` and its `_FILE` form.
2. A dynamically registered Mastodon application for the same server.

To change or disable an app, update the deployment configuration and restart OpenPost.

Bluesky and Discord webhook adapters are built in and do not use this precedence chain. A Discord bot application is a separate instance-owned configuration.

## Secret handling

- Secrets stay in the deployment configuration. OpenPost does not copy them into its database and no API returns them.
- Mastodon apps that OpenPost registers itself are stored encrypted with the key derived from `OPENPOST_ENCRYPTION_KEY`. Back that key up separately from the database and protect both.

Do not put `OPENPOST_PROVIDER_APPS` JSON with client secrets in a Compose file, shell history, image, or repository. Prefer `OPENPOST_PROVIDER_APPS_FILE` or the secret-file mechanism of the deployment platform. A client ID is public application metadata; a client secret is sensitive.

## Applying and removing changes

The provider adapter registry is built once, at startup. Restart through the deployment's normal controlled process, then verify the provider's callback and readiness before allowing production connections.

Removing an app does not revoke credentials at the social network and does not erase existing connected-account tokens. It prevents new OAuth connections and provider operations that require its adapter. Revoke provider-side access in the provider console when that is the intended outcome.

See [Environment Variables](environment-variables.md) for the JSON schema and legacy variables, [Callback URLs](../callback-urls.md) for exact redirect paths, and [Provider Readiness and Launch Gate](../operations/provider-launch-matrix.md) for the separate approval and live-verification requirements.
