### Fixed

- The Posts page's Filters menu shows its Channels, Tags, Source and Date lists beside the menu; they were cut off and could not be read.
- Features that are switched off no longer show up in side entrances: the composer has no Ideas button while AI writing is not set up and no repost rules while Automations is hidden, the Media library offers no image editing, crop, background removal or stock search to people who cannot use them, and the phone's More menu and the command palette list the same pages as the sidebar.
- Opening the old Analytics, Inbox, Scratchpad or Accounts address takes a customer to Insights, Community, Create or Settings › Channels. A hidden page now bounces at once on later visits.
- A channel the plan locks is no longer offered for posting: it has no "new post" button in the sidebar and no free times on Home or in the queue.
- Insights names a range by the workspace's days; it started one day early east of UTC.
- "Create another" also works with Save draft: the draft is saved and the composer stays open on an empty post.
- A new post started from a day in the calendar is set to 9:00 AM.
- Posts tabs fit a phone's width.
- The composer shows a loading mark while it opens.
- Send feedback appears only where the server can deliver it, and What's new opens postmovo.com/news.
- Analytics exports are named `postmovo-analytics-…`.

### Changed

- Tracked links are an admin-only area until the server has a link host (`OPENPOST_LINK_SHARED_HOST` or `OPENPOST_LINK_CNAME`); without one the Links page could not create a link.
- The month calendar's weeks share the height of the window.
