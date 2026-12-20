### Added

- Webhooks can subscribe to three more events:
  - `post.partial`: a post finished, published on some channels and failed on others. It lists each channel's result, with the post link or the error.
  - `account.connected`: a channel was connected, or reconnected after it stopped working.
  - `comment.received`: a post got a new comment. It carries the author and the text.
