package usernames

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalledLeavesTheMadeUpEndingOut(t *testing.T) {
	const id = "4a891d07-1f0e-4c4b-9a55-0c7f3f7f1a11"
	suggested := Candidate(Suggest("", "mia@example.com"), id, 1)
	require.Equal(t, "mia-4a891d", suggested)

	require.Equal(t, "mia", Called("", suggested, id))
	require.Equal(t, "Mia Lang", Called(" Mia Lang ", suggested, id))
	require.Equal(t, "studio-2026", Called("", "studio-2026", id), "a chosen username stays as it is")
}
