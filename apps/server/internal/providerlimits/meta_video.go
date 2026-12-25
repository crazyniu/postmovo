package providerlimits

// Facebook Page Reels: "3 to 90 seconds." and "A reel published as a story on
// a Facebook Page can not exceed 60 seconds." A longer video goes out as a Page
// video instead. Verified 2026-12-24:
// https://developers.facebook.com/docs/video-api/guides/reels-publishing
const (
	FacebookReelMaxDurationSeconds       = 90
	FacebookStoryVideoMaxDurationSeconds = 60
)

// Threads video: "Duration: 300 seconds (5 minutes) maximum" and "File Size:
// 1 GB maximum." Any shape from 0.01:1 to 10:1 is accepted. Verified 2026-12-24:
// https://developers.facebook.com/docs/threads/posts
const (
	ThreadsVideoMaxDurationSeconds = 5 * 60
	ThreadsVideoMaxBytes           = 1024 * 1024 * 1024
)

// ThreadsTopicTagMaxCharacters: "Topic tags must be at least 1 character and no
// more than 50 characters long." Periods and ampersands are not allowed.
// Verified 2026-12-25: https://developers.facebook.com/docs/threads/posts
const ThreadsTopicTagMaxCharacters = 50
