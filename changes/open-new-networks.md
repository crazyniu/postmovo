### Added

- Connect Tumblr, Kick and Dribbble with their own sign-in.
- Previews for Tumblr, Nostr, Whop, Twitch, Kick, WordPress, DEV, Hashnode, listmonk and Dribbble in the composer.
- Delete a published Bluesky, Mastodon or Pixelfed post from PostMovo, with every part of a thread.

### Changed

- Signing in to Mastodon or Pixelfed returns to PostMovo by itself, without a code to paste. Operators set `OPENPOST_MASTODON_REDIRECT_URI` to the Mastodon callback address.

### Fixed

- Published posts on Bluesky, Tumblr, Dribbble, WordPress, DEV, Hashnode and other networks link to the live post.
- Dribbble shots no longer fail after they were uploaded, and titles over 64 characters are caught before publishing.
- The title written for WordPress, DEV, Hashnode, listmonk, Tumblr, Whop and Dribbble is used instead of the first line of the text.
- The aspect ratio notice names the ratio a network takes.
