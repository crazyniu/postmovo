# Approvals and batch scheduling

## Approval

An editor or admin sends a saved draft to one approver. Ordinary posts need no approval. `OPENPOST_CLIENT_REVIEWS_ENABLED` (off by default) admits new requests; existing ones are always enforced.

- The submitted snapshot never changes. The record also pins each destination's effective text, media, settings, account and network policy, so a change to inherited library media is noticed too.
- The approver approves or asks for changes. Repeating a request whose answer was lost returns the same result. Neither creates delivery jobs.
- Changing content, destinations, media or settings invalidates the approval and cancels pending jobs in the same transaction. A review epoch that only grows stops an edit and its undo from reviving an old approval. A new time invalidates it only when the submitted version had a time.
- Queueing and every write to a network check the approval again, media uploads and first comments included. Reading back an already sent post does not need one.
- Community replies are not part of a post's approval. Outside applications cannot call approval operations.

## Review-only approvers

`workspaces.approver_review_only` confines the approvers of one workspace to what they were asked to review. An admin changes it on `PATCH /workspaces/{id}/settings`; turning it off needs a browser session.

`workspaceaccess.Authorize` and `AuthorizeStored` enforce it, not the handlers. A confined approver holds `LevelApprove` and `LevelReview` only; `reviewOnlyKeepsLevel` is an allowlist, so a new level or endpoint is closed to them. An endpoint that asks for `LevelReview` through `requireReviewScope` must answer within the scope of `publicationauth/review_scope.go`:

- a post they were ever asked to review, or one that is scheduled, publishing or published;
- a file attached to such a post or to a version sent to them;
- anything else is answered as not found, and list counts cover visible rows only.

Notifications address members without a request, so `notifications.createWithDB` drops every topic outside `reviewOnlyApproverTopics` for them. A review names its sender by display name or username, never by email address.

`TestReviewOnlyReachableEndpointsAreListed` fails when another file uses the scoped read. `internal/api/review_only_sweep_test.go` calls every operation as a confined approver and expects 403, 404 or an entry in one of its two lists; it does not cover the Echo routes or MCP tools. Signed media links and notifications sent before the setting was turned on stay valid.

## YouTube

A person approves every upload to YouTube, also in a workspace that uses no approvals. A program (an API key, an AI app, the CLI, the SDK, n8n, a connected app, a self-hosted server with a cloud key) prepares drafts and gets no YouTube data. Customers read this in [YouTube needs your approval](https://postmovo.com/docs/automate/data-model#youtube-needs-your-approval).

- `apps/server/internal/youtubepolicy` owns the rule and its messages. The auth middleware marks a request as a program's when it carries a key or a token instead of the person's own sign-in.
- `publicationauth/youtube.go` refuses the receipt a program asks for, and the worker checks the receipt's origin again before it sends. Every queued write needs a receipt, so a new endpoint cannot go around it.
- A handler that answers with YouTube data takes it out through `handlers/postmovo_youtube_access.go`. Webhooks do the same in `lifecycle` and `workspacewebhooks`.
- A destination in `reminder` mode is not affected: the person posts it.

## Scheduling several drafts

Preview and confirmation are separate requests for up to 20 posts; a preview creates nothing.

- Dates are days in the workspace's time zone, on its posting times or at a given rhythm. Clock times that daylight saving skips are left out, repeated ones appear once. Dates the author chose stay. Posts with a time per destination are scheduled one by one.
- Confirming uses the preview's exact time and revision. Every post has its own idempotency receipt, fails alone, and a repeated request neither moves dates nor creates a second job.
- Posts of one series never share a day; the check runs again inside the confirmation.
