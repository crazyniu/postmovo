package engagement

import "time"

// dueSlack makes up for the moments between a sweep and the collections it
// starts. Without it the sweep one interval later came just before a post was
// due again, so fresh comments were read every ten minutes instead of every five.
const dueSlack = sweepInterval / 10

// notDue tells whether the next collection is still ahead. A wait after a
// failure, such as a network's own limit, is kept to the second.
func notDue(status string, next, now time.Time) bool {
	if status == "ok" {
		now = now.Add(dueSlack)
	}
	return next.After(now)
}
