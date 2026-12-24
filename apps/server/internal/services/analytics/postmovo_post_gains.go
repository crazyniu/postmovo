package analytics

// PostMovo fork: posts older than a week are read every few days, so one read
// can bring the views of a whole fortnight.

import "time"

// postGains collects what posts gained per day in one metric.
type postGains struct {
	firstDay string
	byDate   map[string][]DailyBreakdownItem
	// later holds one item per day and account for the posts whose reads lie
	// days apart. Each of them on its own would fill every day of the range.
	later map[string]map[string]DailyBreakdownItem
}

func newPostGains(firstDay string) *postGains {
	return &postGains{firstDay: firstDay, byDate: map[string][]DailyBreakdownItem{}, later: map[string]map[string]DailyBreakdownItem{}}
}

// add books what a post gained between two reads. It is shared evenly over the
// days since the earlier one, because nobody knows on which of them it came;
// booked on the last day it would look like a sudden success.
func (gains *postGains) add(item DailyBreakdownItem, username string, gain int64, since, until string) {
	days := daysAfter(since, until)
	if len(days) < 2 {
		item.Value = gain
		gains.byDate[until] = append(gains.byDate[until], item)
		return
	}
	count := int64(len(days))
	for index, date := range days {
		if date < gains.firstDay {
			continue
		}
		if gains.later[date] == nil {
			gains.later[date] = map[string]DailyBreakdownItem{}
		}
		sum := gains.later[date][item.AccountID]
		sum.AccountID, sum.Key, sum.Label, sum.Platform = item.AccountID, item.AccountID, username, item.Platform
		sum.Value += gain*int64(index+1)/count - gain*int64(index)/count
		gains.later[date][item.AccountID] = sum
	}
}

func (gains *postGains) points() []DailyBreakdownPoint {
	for date, accounts := range gains.later {
		for _, sum := range accounts {
			gains.byDate[date] = append(gains.byDate[date], sum)
		}
	}
	return orderedDailyBreakdown(gains.byDate)
}

// daysAfter lists the calendar days after since, up to and including until.
func daysAfter(since, until string) []string {
	from, fromErr := time.Parse(time.DateOnly, since)
	to, toErr := time.Parse(time.DateOnly, until)
	if fromErr != nil || toErr != nil {
		return nil
	}
	var days []string
	for date := from.AddDate(0, 0, 1); !date.After(to); date = date.AddDate(0, 0, 1) {
		days = append(days, date.Format(time.DateOnly))
	}
	return days
}
