package postmovoplans

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRepliesFromXCountInTheTimeOfThePosts(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(time.Time{})
	test.organization("shop", testNow)
	at := func(day time.Time) { test.plans.now = func() time.Time { return day } }
	read := func(replies int64) {
		t.Helper()
		require.NoError(t, test.plans.CountXReplies(t.Context(), test.db, "ws-shop", replies))
	}
	require.Zero(t, xRepliesLeft(test), "nothing is read without a plan")

	test.subscribe("shop", StatusTrialing, Team)
	require.EqualValues(t, 50, xRepliesLeft(test))
	read(20)
	read(0)
	read(5)
	require.EqualValues(t, 25, xRepliesLeft(test))
	// The trial runs into February and still has the same fifty.
	at(testNow.AddDate(0, 0, TrialDays-1))
	read(30)
	require.Zero(t, xRepliesLeft(test))

	at(testNow.AddDate(0, 0, TrialDays+1))
	test.subscribe("shop", "active", Essentials)
	posts := test.xPosts("shop")
	require.EqualValues(t, 30, posts.RepliesRead, "January's do not count in February")
	require.EqualValues(t, 100, posts.RepliesLimit)
	require.EqualValues(t, 70, xRepliesLeft(test))
	test.subscribe("shop", "active", Agency)
	require.EqualValues(t, 970, xRepliesLeft(test))
}

func xRepliesLeft(test *planTest) int64 {
	test.Helper()
	left, err := test.plans.XRepliesLeft(test.Context(), "ws-shop")
	require.NoError(test, err)
	return left
}

func TestNumbersOnXAreReadForPlansWithPostsThere(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(testNow)
	test.organization("older", testNow.AddDate(0, 0, -1))
	test.organization("newer", testNow)
	reads := func(organization string) bool {
		t.Helper()
		reads, err := test.plans.ReadsX(t.Context(), "ws-"+organization)
		require.NoError(t, err)
		return reads
	}
	require.Equal(t, Free, test.standing("older").Plan)
	require.False(t, reads("older"))
	require.Equal(t, None, test.standing("newer").Plan)
	require.False(t, reads("newer"))
	test.subscribe("newer", StatusTrialing, Essentials)
	require.True(t, reads("newer"))
}
