### Added

- Posting slots can belong to one channel, as in Buffer. A channel with its own slots uses them; other channels keep using the Workspace slots. `POST /api/v1/publications/{id}/queue` and the MCP tool `add_post_to_queue` put a draft in the queue: each channel gets its own next free slot, so one post can go out to different channels at different times. `suggest_next_slot` accepts an `account_id` to look at one channel's queue.
