---
description: What Pinterest needs before people can connect it, and what the adapter publishes.
---

# Pinterest

Production use needs Pinterest's Standard API access. With trial access, Pinterest creates Pins only in its API Sandbox, where only their creator sees them. Add `"sandbox": true` to the Pinterest entry of `OPENPOST_PROVIDER_APPS` to send every call there, and remove it once Standard access is granted. Tokens of one environment do not work in the other, so reconnect accounts after changing it.

## What it does

- OAuth connection, token refresh and revocation
- Image Pins (one to five JPEG, PNG or WebP images) and video Pins (one MP4 with its cover), on a board and an optional section of that board
- Account analytics, and analytics of Pins published through PostMovo

A Pin needs a board. Titles and descriptions have separate limits.

Use the [provider application configuration guide](../configuration/provider-applications.md) for the settings.
