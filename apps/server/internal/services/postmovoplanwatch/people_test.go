package postmovoplanwatch

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

const orgChanged = `{"organization_id":"org"}`

// give puts the organization on a plan without a subscription.
func (test *watchTest) give(plan postmovoplans.Plan) {
	test.Helper()
	_, err := test.plans.SetPlan(test.Context(), "org", plan, 0, "monthly")
	require.NoError(test, err)
}

// access returns what each member of the workspace may do; "-" for nothing.
func (test *watchTest) access() map[string]string {
	test.Helper()
	var members []models.WorkspaceMember
	require.NoError(test, test.db.NewSelect().Model(&members).Where("workspace_id = 'ws'").Scan(test.Context()))
	access := map[string]string{}
	for _, member := range members {
		access[member.UserID] = member.Role
		if member.Status != models.WorkspaceMemberStatusActive {
			access[member.UserID] = "-"
		}
	}
	return access
}

func TestASmallerPlanPausesTheTeamAndALargerOneBringsItBack(t *testing.T) {
	t.Parallel()
	test := newWatchTest(t)
	for index, member := range []models.WorkspaceMember{
		{UserID: "mia", Role: models.WorkspaceRoleAdmin},
		{UserID: "ben", Role: models.WorkspaceRoleEditor},
		{UserID: "eve", Role: models.WorkspaceRoleEditor, Status: models.WorkspaceMemberStatusInactive},
	} {
		member.WorkspaceID, member.CreatedAt = "ws", testNow.Add(time.Duration(index)*time.Minute)
		test.insert(&models.User{ID: member.UserID, Email: member.UserID + "@example.test", Language: "en", CreatedAt: testNow}, &member)
	}
	team := map[string]string{"mia": "admin", "ben": "editor", "eve": "-"}
	members := func() int {
		t.Helper()
		count, err := test.plans.Members(t.Context(), "org")
		require.NoError(t, err)
		return count
	}

	require.Empty(t, test.look(jobregistry.TypePostmovoPlanSweep, "{}"))
	require.Equal(t, team, test.access(), "without a plan somebody has to choose one")
	test.give(postmovoplans.Essentials)
	billing := test.watch.billing
	test.watch.billing = nil
	require.Empty(t, test.look(jobregistry.TypePostmovoPlanChanged, orgChanged))
	require.Equal(t, team, test.access(), "nobody can buy a larger plan yet")
	test.watch.billing = billing

	mails := test.look(jobregistry.TypePostmovoPlanChanged, orgChanged)
	require.Equal(t, map[string]string{"owner": "admin", "mia": "-", "ben": "-", "eve": "-"}, test.access())
	require.Equal(t, 1, members())
	require.Len(t, mails, 2, "one for each")
	for _, mail := range mails {
		require.Contains(t, []string{"mia@example.test", "ben@example.test"}, mail.Recipient)
		require.Equal(t, "Your access to One is paused", mail.Title)
		require.Empty(t, mail.ActionURL, "there is nothing they could do")
	}

	test.give(postmovoplans.Team)
	require.Len(t, test.look(jobregistry.TypePostmovoPlanSweep, "{}"), 2, "no mail about access that is back")
	team["owner"] = "admin"
	require.Equal(t, team, test.access(), "whom an administrator deactivated stays out")
	require.Equal(t, 3, members())
}

func TestWhoPaysHearsWhichPostsWaitOnLockedChannels(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		begin func(*watchTest)
		job   string
		body  string
	}{
		"a smaller plan": {
			func(test *watchTest) { test.give(postmovoplans.Essentials) }, jobregistry.TypePostmovoPlanChanged,
			"Your plan covers 5 channels. Planned posts waiting on the others: 1. Choose which channels stay in use, or a larger plan.",
		},
		"the end of a trial without a card": {
			func(test *watchTest) {
				// The organization is older than the end of the Free plan. The plans
				// keep their own time.
				test.plans.Sell(testNow.Add(time.Hour))
				test.watch.now = time.Now
				test.insert(&models.OrganizationPlan{OrganizationID: "org", Plan: string(postmovoplans.Free), TrialEndsAt: time.Now().Add(-time.Hour)})
			}, jobregistry.TypePostmovoPlanSweep,
			"Your plan covers 3 channels. Planned posts waiting on the others: 1. Choose which channels stay in use, or a larger plan.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			watch := newWatchTest(t)
			for _, id := range []string{"channel-2", "channel-3", "channel-4", "channel-5", "channel-6"} {
				watch.connect(id)
			}
			for post, channel := range map[string]string{"waits": "channel-6", "goes out": "channel-1"} {
				watch.insert(
					&models.Publication{ID: post, WorkspaceID: "ws", CreatedByID: "owner", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusScheduled},
					&models.Rendition{ID: post, PublicationID: post, SocialAccountID: channel, Platform: "threads", Profile: models.ContentProfileShortText, Status: models.RenditionStatusScheduled},
				)
			}
			test.begin(watch)

			mails := watch.look(test.job, orgChanged)
			require.Len(t, mails, 1)
			require.Equal(t, "Posts wait on locked channels", mails[0].Title)
			require.Equal(t, test.body, mails[0].Body)
			require.Equal(t, "Choose channels", mails[0].ActionLabel)
			require.Equal(t, "https://app.example.test/settings?tab=plans&workspace_id=ws&channels=1", mails[0].ActionURL)
		})
	}
}

func TestPlannedPostsGoOnOnAChannelThatIsChosen(t *testing.T) {
	t.Parallel()
	test := newWatchTest(t)
	kept := []string{"channel-2", "channel-3", "channel-4", "channel-5", "channel-6"}
	for _, id := range kept {
		test.connect(id)
	}
	test.give(postmovoplans.Essentials)
	test.insert(&models.ChannelQueuePause{SocialAccountID: "channel-6", WorkspaceID: "ws", PausedAt: testNow})
	test.look(jobregistry.TypePostmovoPlanSweep, "{}")
	require.Empty(t, test.resumed, "the newest is locked")

	require.NoError(t, test.plans.KeepChannels(t.Context(), "org", []string{"ws"}, kept))
	var jobs []models.Job
	require.NoError(t, test.db.NewSelect().Model(&jobs).
		Where("type = ? AND payload::jsonb->>'channels_only' = 'true'", jobregistry.TypePostmovoPlanChanged).Scan(t.Context()))
	require.Len(t, jobs, 1)
	require.NoError(t, test.watch.HandleJob(t.Context(), jobs[0].Type, jobs[0].Payload))
	require.Equal(t, []string{"channel-6"}, test.resumed)
}
