### Fixed

- The calendar shows a post on every day one of its channels goes out, and a channel that was sent stays on the day it went out.
- Posting goals and the weekly score count each channel's post on the day it really went out.
- The Free plan's scheduled-post limit holds when posts are scheduled at the same moment, counts each channel at its own time, and no longer stops a post that goes out right away.
- AI clients that ask for usage read the plan the workspace is on now.
- API request limits hold when many requests arrive at once.
- Resending a webhook delivery several times sends it once, resending during an attempt queues it again, and a late failure no longer overwrites a delivery that arrived.
