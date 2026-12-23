---
description: How Telegram bot mode connects, publishes and measures.
---

# Telegram bot mode

One bot belongs to the whole instance. Its token and webhook secret stay in the encrypted operator configuration and never reach workspace data, jobs, logs or API responses. A `/connect` command is shown once and expires after 15 minutes.

## What it does

- Connects a channel or supergroup, and checks its identity and the bot's rights again before each post
- Sends text of up to 4,096 characters, or up to 10 media items with a caption of up to 1,024 characters; a longer caption continues in a visible follow-up message
- Counts reactions on channel posts from the moment the bot joins; earlier messages are not read

Webhook requests without the configured secret header are refused. Never log raw updates or bot credentials.

Use the [provider application configuration guide](../configuration/provider-applications.md) for the settings.
