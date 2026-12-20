### Added

- Webhooks can subscribe to `channel.disconnected`: sent when a channel stops working, because its sign-in expired or was withdrawn on the network, or someone disconnected it. The event carries the channel, its network and the reason.
- When a webhook endpoint fails five times in a row, its creator and the workspace's admins get a notification and, by default, an email.
