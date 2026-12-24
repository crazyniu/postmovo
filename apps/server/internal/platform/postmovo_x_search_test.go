package platform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestXSearchGoesOnOnlyFromARecentReply(t *testing.T) {
	t.Parallel()
	// The post Wikipedia's article on these IDs takes as its example.
	const reply = "1541815603606036480"
	made := time.Date(2022, 6, 28, 16, 7, 40, 0, time.UTC)
	require.Equal(t, reply, xSearchFrom(reply, made.Add(6*24*time.Hour)))
	require.Empty(t, xSearchFrom(reply, made.Add(7*24*time.Hour)))
	require.Empty(t, xSearchFrom("", made))
	require.Empty(t, xSearchFrom("not-a-number", made))
}
