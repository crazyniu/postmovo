package postmovoplans

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func (test *planTest) locked(organization string) []string {
	test.Helper()
	_, locked, err := test.plans.Channels(test.Context(), test.standing(organization))
	require.NoError(test, err)
	return locked
}

func (test *planTest) give(organization string, plan Plan) {
	test.Helper()
	_, err := test.plans.SetPlan(test.Context(), organization, plan, 0, "monthly")
	require.NoError(test, err)
}

func TestSomebodyChoosesWhichChannelsStay(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.organization("one", testNow)
	test.insert(
		&models.Workspace{ID: "ws-other", Name: "other", OrganizationID: "one", CreatedAt: testNow},
		&models.SocialAccount{ID: "elsewhere", WorkspaceID: "ws-other", Platform: "threads", AccountID: "elsewhere", Slug: "elsewhere", AccessTokenEnc: []byte("token"), IsActive: true},
	)
	for number := 1; number <= 5; number++ {
		test.connect("one", "threads", strconv.Itoa(number))
	}
	test.give("one", Essentials)
	require.Equal(t, []string{"one5"}, test.locked("one"), "the newest")
	choice := func() Choice {
		t.Helper()
		choice, err := test.plans.Choice(t.Context(), "one", []string{"ws-one"})
		require.NoError(t, err)
		return choice
	}
	require.Equal(t, 4, choice().Places, "the other workspace uses one of the five")
	require.Len(t, choice().Channels, 5)

	keep := func(channels ...string) error {
		return test.plans.KeepChannels(t.Context(), "one", []string{"ws-one"}, channels)
	}
	for name, channels := range map[string][]string{
		"too many":                {"one1", "one2", "one3", "one4", "one5"},
		"too few":                 {"one1", "one2", "one3"},
		"one twice":               {"one1", "one2", "one3", "one3"},
		"another workspace's":     {"one1", "one2", "one3", "elsewhere"},
		"none":                    nil,
		"one that does not exist": {"one1", "one2", "one3", "one9"},
	} {
		require.ErrorIs(t, keep(channels...), ErrNoChoice, name)
	}
	require.Equal(t, []string{"one5"}, test.locked("one"), "nothing changed")

	require.NoError(t, keep("one2", "one3", "one4", "one5"))
	require.Equal(t, []string{"one1"}, test.locked("one"))
	for _, channel := range choice().Channels {
		require.Equal(t, channel.ID == "one1", channel.Locked, channel.ID)
	}
	test.give("one", Team)
	require.Empty(t, test.locked("one"))
	test.give("one", Essentials)
	require.Equal(t, []string{"one1"}, test.locked("one"), "the choice is remembered")
}

func TestAChannelThePlanDoesNotConnectCannotBeKept(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.organization("free", testNow)
	test.connect("free", "x", "x")
	for number := 1; number <= 4; number++ {
		test.connect("free", "threads", strconv.Itoa(number))
	}
	choice, err := test.plans.Choice(t.Context(), "free", []string{"ws-free"})
	require.NoError(t, err)
	require.Equal(t, 3, choice.Places)
	require.True(t, choice.Channels[0].Closed)
	require.True(t, choice.Channels[0].Locked)
	keep := func(channels ...string) error {
		return test.plans.KeepChannels(t.Context(), "free", []string{"ws-free"}, channels)
	}
	require.ErrorIs(t, keep("freex", "free1", "free2"), ErrNoChoice)
	require.NoError(t, keep("free2", "free3", "free4"))
	require.ElementsMatch(t, []string{"freex", "free1"}, test.locked("free"))
}
