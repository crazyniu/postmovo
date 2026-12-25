# Approvals and batch scheduling

## Approval

An editor or admin sends a saved draft to one approver. Ordinary posts need no approval. `OPENPOST_CLIENT_REVIEWS_ENABLED` (off by default) admits new requests; existing ones are always enforced.

- The submitted snapshot never changes. The record also pins each destination's effective text, media, settings, account and network policy, so a change to inherited library media is noticed too.
- The approver approves or asks for changes. Repeating a request whose answer was lost returns the same result. Neither creates delivery jobs.
- Changing content, destinations, media or settings invalidates the approval and cancels pending jobs in the same transaction. A review epoch that only grows stops an edit and its undo from reviving an old approval. A new time invalidates it only when the submitted version had a time.
- Queueing and every write to a network check the approval again, media uploads and first comments included. Reading back an already sent post does not need one.
- Replies in the Inbox are not part of a post's approval. Outside applications cannot call approval operations.

## Review-only approvers

`workspaces.approver_review_only` confines the approvers of one workspace to what they were asked to review. An admin changes it on `PATCH /workspaces/{id}/settings`; turning it off needs a browser session.

`workspaceaccess.Authorize` and `AuthorizeStored` enforce it, not the handlers. A confined approver holds `LevelApprove` and `LevelReview` only; `reviewOnlyKeepsLevel` is an allowlist, so a new level or endpoint is closed to them. An endpoint that asks for `LevelReview` through `requireReviewScope` must answer within the scope of `publicationauth/review_scope.go`:

- a post they were ever asked to review, or one that is scheduled, publishing or published;
- a file attached to such a post or to a version sent to them;
- anything else is answered as not found, and list counts cover visible rows only.

Notifications address members without a request, so `notifications.createWithDB` drops every topic outside `reviewOnlyApproverTopics` for them. A review names its sender by display name or username, never by email address.

`TestReviewOnlyReachableEndpointsAreListed` fails when another file uses the scoped read. `internal/api/review_only_sweep_test.go` calls every operation as a confined approver and expects 403, 404 or an entry in one of its two lists; it does not cover the Echo routes or MCP tools. Signed media links and notifications sent before the setting was turned on stay valid.

## YouTube

YouTube's API policies ask for the person's consent to every upload and comment. `internal/youtubepolicy` marks requests made with a key or token (REST, MCP, CLI, SDK, n8n, connected apps) as coming from outside. What they send to YouTube waits; all other networks, and everything a person does in the app, are unaffected.

- **Videos.** `youtube_upload_approvals` holds one row per approved version: post, channel, and the content, media and settings hashes of the authorization receipt. The time is not part of it. `publicationauth/youtube.go` writes a row when a person sends, plans or approves a video. Cancelling a post deletes its rows.
- **The hold.** The worker checks the row right before it uploads (`publisher/postmovo_youtube_approval.go`). Without one the rendition stays `scheduled` and answers `awaiting_approval`. Approving it after its time enqueues it at once. Reminder destinations never wait.
- **Editing.** When a person edits a video that waits, it keeps waiting; when they edit one that was approved, the new version is approved with it. A program's edit always waits.
- **Replies.** `engagement/postmovo_prepared_reply.go` stores a program's reply on the comment (`prepared_reply`) until a person sends it from the Inbox. A comment that PostMovo does not hold is refused with `409`.
- **Refused with `403`** from outside: approving a video, deleting a published one, and hiding, deleting or liking a comment.
- **Notices.** The author hears of a waiting video when it is planned and again when its time has come, under the review topic.

The home page and the privacy policy describe this. Change them together with the code.

## Scheduling several drafts

Preview and confirmation are separate requests for up to 20 posts; a preview creates nothing.

- Dates are days in the workspace's time zone, on its posting times or at a given rhythm. Clock times that daylight saving skips are left out, repeated ones appear once. Dates the author chose stay. Posts with a time per destination are scheduled one by one.
- Confirming uses the preview's exact time and revision. Every post has its own idempotency receipt, fails alone, and a repeated request neither moves dates nor creates a second job.
- Posts of one series never share a day; the check runs again inside the confirmation.
