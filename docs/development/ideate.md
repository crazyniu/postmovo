# Writing posts with AI

The builder (`services/publicationbuilder`, web in `lib/post-builder` and `components/post-builder`) turns one idea into four complete alternatives, or into a series of up to three complementary posts. The author compares, edits and picks one; that creates a draft. It never publishes.

## Flow

- `/create` lists ideas (Scratchpad items) with their notes, sources and proposed text. An idea alone creates no post. When an alternative is chosen, the builder links its draft to the idea at the revision it read; on a conflict the draft and the newer note both stay.
- `workspace-shell.svelte` mounts one lazy `ideate-host`. A build keeps running on the server when the dialog closes, and `/create?build=` opens it again. The browser keeps the input, the idempotency key and unsaved edits for the session; the stored build is authoritative.
- Attachments are private context until the author allows each one to appear in a post.
- Choosing an alternative saves only its own pictures to the library and creates the post with a version per channel. `option_commit.go` checks the edits, sources, media ownership and readiness first; a second, competing choice cannot replace the first.
- A required picture or video is stored on the first segment as `settings.attachment_requirement`. It blocks scheduling until a file of that type is attached, or until the author reviews the text without it.

## Generation

`options.go` owns the four alternatives (`option_count: 4`; without it the older single build runs), `series.go` the series (`series_count`, not together with `option_count`). A series plan creates no posts; each child is its own build with an ID fixed before it is queued, so a retry reuses it, and it works from the source as it was at planning time.

1. Take one snapshot of source, voice and what each channel allows, including every format that shares an output such as `x.post`.
2. Plan the treatments. All four may be plain text; there is no quota of formats.
3. Write text and visuals together. Fixed choices of the author go in as input and are never generated.
4. Validate count, channels, limits, sources, media and distinct content. Invalid output is repaired at most once per stage within the deadline of 180 seconds.
5. The decision model (`OPENPOST_DECISION_MODEL`) looks for contradictions, invented evidence and ignored choices; from 0.90 a finding goes to the writer. If the model refuses or is missing, the generative review alone decides. Then one review compares the alternatives, with one rewrite at most.

A failed build says so and offers a retry; the job itself retries once before that. There are no partial results. `go test -v ./internal/services/publicationbuilder -run TestSingleBuildReviewFixtures` runs the scripted comparison of the review steps.

## Voice and honesty

- Text is written in the workspace's voice profile, or the one assigned to the channel or named by the build. The app has no page for profiles; saved ones keep working. Editing a post trains nothing.
- Another author's text gives structure only, never their words or experience as the user's own.
- Never invent evidence. A joke that could pass for a real document says that it is one.
- X, Threads, Bluesky and Mastodon publish no formula for reach. Keep ranking claims out of prompts, and claim no better reach from generated posts.
