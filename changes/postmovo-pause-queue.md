### Changed

- A channel's queue can be paused and resumed, as in Buffer. Paused channels hold their scheduled posts (Share now still publishes); resuming moves posts whose time passed to the channel's next free posting times in their original order. API: `POST /accounts/{id}/queue/pause` and `/resume`, `GET /posting-schedules/queue-pauses`; MCP: `pause_channel_queue`, `resume_channel_queue`.
