### Changed

- Workspaces can send signed post events to their own https endpoints: `post.scheduled`, `post.published`, `post.failed` and `post.cancelled`. Each request carries `X-PostMovo-Signature` (`v1=` and a hex HMAC-SHA256 of the timestamp, a dot and the body); the secret is shown once when the endpoint is added. Failed deliveries retry with backoff and can be resent. API: `/webhooks` and `/webhooks/deliveries`.
