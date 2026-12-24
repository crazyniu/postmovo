package platform

import (
	"strconv"
	"time"
)

const (
	// xSearchReach is how far back X's recent search looks, less an hour.
	xSearchReach = 7*24*time.Hour - time.Hour
	// xIDEpoch is the moment, in Unix milliseconds, from which X counts the
	// time inside its IDs.
	xIDEpoch = 1288834974657
)

// xSearchFrom is the reply a search goes on from. X refuses one older than its
// search reaches; without it the search finds the same, for all it finds is
// newer.
func xSearchFrom(sinceID string, now time.Time) string {
	id, err := strconv.ParseInt(sinceID, 10, 64)
	if err != nil || now.Sub(time.UnixMilli(id>>22+xIDEpoch)) > xSearchReach {
		return ""
	}
	return sinceID
}
