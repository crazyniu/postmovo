package postmovoplans

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/testdb"
)

var testNow = time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)

// planTest has organizations with one workspace each, whose id is "ws-" and
// the organization's.
type planTest struct {
	*testing.T
	db    *bun.DB
	plans *Service
}

func newPlanTest(t *testing.T) *planTest {
	t.Helper()
	db := testdb.New(t)
	plans := NewService(db)
	plans.now = func() time.Time { return testNow }
	_, err := db.NewInsert().Model(&models.User{ID: "owner", Email: "owner@example.test", CreatedAt: testNow}).Exec(t.Context())
	require.NoError(t, err)
	return &planTest{T: t, db: db, plans: plans}
}

func (test *planTest) insert(rows ...any) {
	test.Helper()
	for _, row := range rows {
		_, err := test.db.NewInsert().Model(row).Exec(test.Context())
		require.NoError(test, err)
	}
}

func (test *planTest) organization(id string, created time.Time) {
	test.Helper()
	test.insert(
		&models.Organization{ID: id, Name: id, CreatedByID: "owner", CreatedAt: created},
		&models.Workspace{ID: "ws-" + id, Name: id, OrganizationID: id, CreatedAt: created},
	)
}

func (test *planTest) connect(organization, network, account string) {
	test.Helper()
	test.insert(&models.SocialAccount{
		ID: organization + account, WorkspaceID: "ws-" + organization, Platform: network, AccountID: account, AccountUsername: "@" + account,
		Slug: account, AccessTokenEnc: []byte("token"), IsActive: true,
	})
}

func (test *planTest) standing(organization string) Standing {
	test.Helper()
	standing, err := test.plans.Standing(test.Context(), organization)
	require.NoError(test, err)
	return standing
}

func (test *planTest) subscribe(organization, status string, plan Plan) {
	test.Helper()
	require.NoError(test, test.plans.ApplySubscription(test.Context(), organization, Subscription{
		Store: StorePaddle, ID: "sub-" + organization, Status: status, UpdatedAt: test.plans.now(), RenewsAt: testNow.AddDate(0, 0, TrialDays),
	}, plan, "monthly"))
}

func TestAChangedPlanIsFollowedOnce(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.organization("one", testNow)
	followed := func() int {
		t.Helper()
		count, err := test.db.NewSelect().Model((*models.Job)(nil)).
			Where("type = 'postmovo_plan_changed' AND payload::jsonb->>'organization_id' = 'one'").Count(t.Context())
		require.NoError(t, err)
		return int(count)
	}
	for _, step := range []struct {
		name, status string
		plan         Plan
		want         int
	}{
		{"it begins", StatusTrialing, Essentials, 1},
		{"it is paid", "active", Essentials, 1},
		{"it grows", "active", Team, 2},
		{"a payment fails", "past_due", Team, 2},
		{"it ends", "canceled", Team, 3},
	} {
		test.subscribe("one", step.status, step.plan)
		require.Equal(t, step.want, followed(), step.name)
	}
	_, err := test.plans.SetPlan(t.Context(), "one", Agency, 0, "monthly")
	require.NoError(t, err)
	require.Equal(t, 4, followed(), "an administrator gives one")
}

func TestOnlyOlderOrganizationsKeepTheFreePlan(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	ends := testNow.AddDate(0, 0, -5)
	test.organization("older", ends.Add(-time.Second))
	test.organization("newer", ends)
	goesOut := func(organization string) error {
		return test.plans.RequirePublishing(t.Context(), test.db, "ws-"+organization)
	}

	// Until plans are on sale, and while no date is set, everybody has Free.
	require.Equal(t, Free, test.standing("newer").Plan)
	test.plans.Sell(time.Time{})
	require.Equal(t, Free, test.standing("newer").Plan)
	require.NoError(t, goesOut("newer"))

	test.plans.Sell(ends)
	require.Equal(t, Free, test.standing("older").Plan)
	require.NoError(t, goesOut("older"))
	fresh := test.standing("newer")
	require.Equal(t, None, fresh.Plan)
	require.False(t, fresh.Paid())
	require.Zero(t, fresh.PaidChannels)
	require.True(t, fresh.Limits.X, "every network can be connected and prepared for")
	var refusal *PlanRequiredError
	require.ErrorAs(t, goesOut("newer"), &refusal)

	test.subscribe("newer", StatusTrialing, Essentials)
	trial := test.standing("newer")
	require.Equal(t, Essentials, trial.Plan)
	require.True(t, trial.TrialActive)
	require.False(t, trial.Paid())
	require.Equal(t, testNow.AddDate(0, 0, TrialDays), trial.TrialEndsAt.UTC())
	require.EqualValues(t, 5, trial.PaidChannels)
	require.NoError(t, goesOut("newer"))
	for organization, want := range map[string]Plan{"newer": None, "older": Free} {
		after, err := test.plans.PlanWithoutPayment(t.Context(), organization)
		require.NoError(t, err)
		require.Equal(t, want, after, organization)
	}

	// Without the subscription the organization is where it began.
	test.subscribe("newer", "canceled", Essentials)
	require.Equal(t, None, test.standing("newer").Plan)
	require.ErrorAs(t, goesOut("newer"), &refusal)
	_, err := test.plans.ClaimTrial(t.Context(), "newer")
	require.ErrorIs(t, err, ErrTrialNeedsPlan)
}

func TestTheEndOfATrialWithACardIsKept(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	now := testNow
	test.plans.now = func() time.Time { return now }
	planned := testNow.AddDate(0, 0, TrialDays)
	early := testNow.AddDate(0, 0, 3)
	ended := func(organization string) time.Time {
		t.Helper()
		var row models.OrganizationPlan
		require.NoError(t, test.db.NewSelect().Model(&row).Where("organization_id = ?", organization).Scan(t.Context()))
		require.False(t, row.TrialStartedAt.IsZero(), "the trial is used up either way")
		return row.CardTrialEndsAt.UTC()
	}
	for _, scenario := range []struct {
		name, first, then string
		at, want          time.Time
	}{
		{"paid-after", StatusTrialing, "active", planned.Add(time.Minute), planned},
		{"unpaid-after", StatusTrialing, "canceled", planned.Add(time.Minute), planned},
		{"paid-early", StatusTrialing, "active", early, early},
		{"cancelled-early", StatusTrialing, "canceled", early, early},
		{"paid-from-the-start", "active", "active", early, time.Time{}},
	} {
		now = testNow
		test.organization(scenario.name, testNow)
		test.subscribe(scenario.name, scenario.first, Team)
		if scenario.first == StatusTrialing {
			require.Equal(t, planned, ended(scenario.name), scenario.name)
		}
		now = scenario.at
		test.subscribe(scenario.name, scenario.then, Team)
		require.Equal(t, scenario.want, ended(scenario.name), scenario.name)
		now = scenario.at.AddDate(0, 1, 0)
		test.subscribe(scenario.name, scenario.then, Team)
		require.Equal(t, scenario.want, ended(scenario.name), scenario.name+": a later month changes nothing")
	}

	// A subscription of a phone store that moves takes its trial along.
	now = testNow
	phone := Subscription{Store: StoreAppStore, ID: "phone", Status: StatusTrialing, UpdatedAt: testNow, RenewsAt: planned}
	for _, organization := range []string{"before", "after"} {
		test.organization(organization, testNow)
		require.NoError(t, test.plans.ApplySubscription(t.Context(), organization, phone, Team, "monthly"))
		require.Equal(t, planned, ended(organization))
		if organization == "before" {
			require.NoError(t, test.plans.ReleaseSubscription(t.Context(), organization, StoreAppStore, phone.ID))
			require.True(t, ended(organization).IsZero())
		}
	}
}

func TestAChannelHasOneFreeTrial(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(testNow)
	for _, id := range []string{"first", "second", "third"} {
		test.organization(id, testNow)
	}
	offer := func(organization string) (bool, string) {
		available, used, err := test.plans.TrialOffer(t.Context(), test.standing(organization))
		require.NoError(t, err)
		return available, used
	}
	joining := func(organization, account string) error {
		return test.plans.CheckConnecting(t.Context(), test.db, "ws-"+organization, []Channel{{Platform: "threads", AccountID: account, Name: "@" + account}})
	}

	test.connect("first", "threads", "shop")
	available, _ := offer("first")
	require.True(t, available)
	test.subscribe("first", StatusTrialing, Team)
	available, _ = offer("first")
	require.False(t, available, "the trial runs once")
	require.NoError(t, joining("first", "blog"), "a trial takes in new channels")
	test.connect("first", "threads", "blog")

	// The same channel in another account does not start a second trial.
	test.connect("second", "threads", "shop")
	available, used := offer("second")
	require.False(t, available)
	require.Equal(t, "@shop", used)

	// Nor does it join a trial that began with other channels. The same name on
	// another network is another channel.
	test.connect("third", "bluesky", "shop")
	available, _ = offer("third")
	require.True(t, available)
	test.subscribe("third", StatusTrialing, Essentials)
	for _, account := range []string{"shop", "blog"} {
		var limit *LimitError
		require.ErrorAs(t, joining("third", account), &limit)
		require.Contains(t, limit.Message, "@"+account)
	}
	require.NoError(t, joining("first", "shop"), "its own channel comes back")

	// Whoever pays connects what they like, and nothing is remembered of a
	// channel after it was disconnected.
	test.subscribe("third", "active", Essentials)
	require.NoError(t, joining("third", "shop"))
	_, err := test.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("is_active = FALSE").Where("workspace_id = ?", "ws-first").Exec(t.Context())
	require.NoError(t, err)
	available, _ = offer("second")
	require.True(t, available)
}

func TestMediaStorageIsTheOrganizations(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.organization("one", testNow)
	test.insert(
		&models.Workspace{ID: "ws-more", Name: "more", OrganizationID: "one", CreatedAt: testNow},
		&models.MediaAttachment{ID: "film", WorkspaceID: "ws-more", FilePath: "film.mp4", FileHash: "film", MimeType: "video/mp4", Size: 1 << 30},
	)
	upload := func(workspace string, stored, size int64) entitlements.Decision {
		decision, err := test.plans.Check(t.Context(), entitlements.Request{WorkspaceID: workspace, Limit: entitlements.LimitMediaBytesStored, Current: stored, Amount: size})
		require.NoError(t, err)
		return decision
	}
	// Free keeps 2 GB, and the other workspace holds one of them.
	require.True(t, upload("ws-one", 0, 1<<30).Allowed)
	full := upload("ws-one", 0, 1<<30+1)
	require.False(t, full.Allowed)
	require.EqualValues(t, 1<<30, full.Current)
	require.False(t, upload("ws-more", 1<<30, 1<<30+1).Allowed, "its own media counts once")
	stored, err := test.plans.StoredBytes(t.Context(), "one")
	require.NoError(t, err)
	require.EqualValues(t, 1<<30, stored)

	_, err = test.plans.SetPlan(t.Context(), "one", Essentials, 0, "monthly")
	require.NoError(t, err)
	require.True(t, upload("ws-one", 0, 1<<30+1).Allowed)
}
