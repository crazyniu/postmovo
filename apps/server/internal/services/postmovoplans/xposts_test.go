package postmovoplans

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/providerwrite"
)

// onX takes posts one after the other, as the publisher does right before it
// sends them, and returns the first refusal.
func (test *planTest) onX(organization, link string, operations ...string) error {
	test.Helper()
	for _, operation := range operations {
		if err := test.plans.TakeXPost(test.Context(), "ws-"+organization, operation, link); err != nil {
			return err
		}
	}
	return nil
}

func (test *planTest) xPosts(organization string) XPosts {
	test.Helper()
	posts, err := test.plans.XPosts(test.Context(), test.standing(organization))
	require.NoError(test, err)
	return posts
}

// fillX uses all but one of the plan's posts.
func (test *planTest) fillX(organization string) {
	test.Helper()
	posts := test.xPosts(organization)
	uses := make([]models.XPostUse, 0, posts.Limit)
	for i := posts.Used + 1; i < posts.Limit; i++ {
		uses = append(uses, models.XPostUse{OperationID: fmt.Sprintf("%s-used-%d", organization, i), OrganizationID: organization, CreatedAt: test.plans.now()})
	}
	test.insert(&uses)
}

func refusedOnX(t *testing.T, err error, message string, links bool) {
	t.Helper()
	var refusal *XPostsError
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, message, refusal.Message)
	require.Equal(t, links, refusal.Links)
	require.NotContains(t, refusal.DeliveryFailure().Message, "$", "a failed post shows in the phone app, which names no price of the web")
}

func TestPostsOnXCountByTheMonth(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(time.Time{})
	test.organization("shop", testNow)
	refusedOnX(t, test.onX("shop", "", "none"), "X is part of the paid plans. Choose a plan to post there.", false)

	test.subscribe("shop", "active", Essentials)
	test.insert(&models.XPostUse{OperationID: "december", OrganizationID: "shop", CreatedAt: testNow.AddDate(0, -1, 0)})
	require.Equal(t, XPosts{Limit: 100, RepliesLimit: 100, RenewsAt: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), Packs: true}, test.xPosts("shop"))
	test.fillX("shop")
	require.NoError(t, test.onX("shop", "", "last", "last", "last"), "a post that is sent again counts once")
	require.EqualValues(t, 100, test.xPosts("shop").Used)
	full := "Your plan includes 100 X posts a month, and there is no room left for this one. Upgrade for more, or pick another month."
	refusedOnX(t, test.onX("shop", "", "over"), full, false)

	check := func(at time.Time, posts int) error {
		planned := make([]XPost, posts)
		for i := range planned {
			planned[i].At = at
		}
		return test.plans.CheckXPosts(t.Context(), test.db, "ws-shop", "", planned)
	}
	refusedOnX(t, check(testNow.Add(-time.Hour), 1), full, false)
	refusedOnX(t, check(testNow.AddDate(0, 0, 5), 1), full, false)
	require.NoError(t, check(testNow.AddDate(0, 1, 0), 100), "next month has its own posts")
	refusedOnX(t, check(testNow.AddDate(0, 1, 0), 101), full, false)

	// A larger plan has room at once; the largest one can't be upgraded.
	test.subscribe("shop", "active", Agency)
	require.NoError(t, test.onX("shop", "", "over"))
	test.fillX("shop")
	require.NoError(t, test.onX("shop", "", "thousandth"))
	refusedOnX(t, test.onX("shop", "", "more"), "Your plan includes 1000 X posts a month, and there is no room left for this one. Pick another month.", false)
}

func TestAFreeTrialHasItsOwnPostsOnX(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(time.Time{})
	test.organization("shop", testNow)
	test.subscribe("shop", StatusTrialing, Team)
	require.Equal(t, XPosts{Limit: 10, RepliesLimit: 50, Packs: true}, test.xPosts("shop"))
	test.fillX("shop")
	require.NoError(t, test.onX("shop", "", "tenth"))
	// The trial runs into the next month and still has the same ten.
	test.plans.now = func() time.Time { return testNow.AddDate(0, 0, TrialDays-1) }
	refusedOnX(t, test.onX("shop", "", "eleventh"), "The free trial includes 10 X posts, and there is no room left for this one. More come once the plan is paid.", false)
	later := []XPost{{At: testNow.AddDate(0, 0, TrialDays+1)}}
	require.NoError(t, test.plans.CheckXPosts(t.Context(), test.db, "ws-shop", "", later), "the plan is paid by then")
}

func TestPostsWithALinkComeOutOfPacks(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(time.Time{})
	test.organization("shop", testNow)
	test.subscribe("shop", StatusTrialing, Essentials)
	link := "https://example.com"
	missing := "X charges extra for posts with a link, and this one has https://example.com. Take the link out, or add 40 posts with a link for $10 under Settings › Plans and billing."
	refusedOnX(t, test.onX("shop", link, "first"), missing, true)

	for _, isNew := range []bool{true, false} {
		added, err := test.plans.AddXLinks(t.Context(), "shop", "txn_1", 2)
		require.NoError(t, err)
		require.Equal(t, isNew, added, "a payment is added once")
	}
	require.NoError(t, test.onX("shop", link, "first", "second", "second"))
	posts := test.xPosts("shop")
	require.EqualValues(t, 2, posts.LinksBought)
	require.EqualValues(t, 2, posts.LinksUsed)
	require.Zero(t, posts.Used, "the trial's own posts stay")
	refusedOnX(t, test.onX("shop", link, "third"), missing, true)

	// Who has a plan of a phone store can buy a pack on the web. A trial without
	// a card can't, and a plan that support gave has no bill at all.
	test.organization("phone", testNow)
	require.NoError(t, test.plans.ApplySubscription(t.Context(), "phone", Subscription{Store: StoreAppStore, ID: "store", Status: "active", UpdatedAt: testNow, RenewsAt: testNow.AddDate(0, 1, 0)}, Team, "monthly"))
	refusedOnX(t, test.onX("phone", link, "phone"), missing, true)
	test.organization("trial", testNow)
	test.insert(&models.OrganizationPlan{
		OrganizationID: "trial", Plan: string(Free), TrialStartedAt: testNow, TrialEndsAt: testNow.AddDate(0, 0, TrialDays), UpdatedAt: testNow,
	})
	takeOut := "X charges extra for posts with a link, and this one has https://example.com. Take the link out to post it."
	refusedOnX(t, test.onX("trial", link, "trial"), takeOut, false)
	test.organization("ours", testNow)
	_, err := test.plans.SetPlan(t.Context(), "ours", Agency, 0, "monthly")
	require.NoError(t, err)
	require.NoError(t, test.onX("ours", link, "ours"))
	require.Equal(t, XPosts{Used: 1, Limit: 1000, RepliesLimit: 1000, RenewsAt: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)}, test.xPosts("ours"))

	// While a post is written, only somebody who cannot buy a pack hears of it.
	writing := func(organization string) error {
		return test.plans.CheckXLink(t.Context(), "ws-"+organization, link)
	}
	refusedOnX(t, writing("trial"), takeOut, false)
	require.NoError(t, writing("shop"))
	require.NoError(t, writing("phone"))
	require.NoError(t, writing("ours"))
	_, err = test.plans.AddXLinks(t.Context(), "trial", "txn_2", 1)
	require.NoError(t, err)
	require.NoError(t, writing("trial"))
}

func TestAPostXDidNotTakeIsGivenBack(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.organization("shop", testNow)
	test.connect("shop", "x", "shop")
	_, err := test.plans.SetPlan(t.Context(), "shop", Essentials, 0, "monthly")
	require.NoError(t, err)
	for status, counted := range map[string]int64{
		providerwrite.StatusDefiniteFailure: 0, providerwrite.StatusAccepted: 1, providerwrite.StatusAmbiguous: 1, providerwrite.StatusSending: 1, "": 0,
	} {
		before := test.xPosts("shop").Used
		operation := "write-" + status
		require.NoError(t, test.onX("shop", "", operation))
		if status != "" {
			test.insert(&models.ProviderWriteAttempt{
				ID: operation, OperationID: operation, AttemptNumber: 1, WorkspaceID: "ws-shop", SocialAccountID: "shopshop", TargetKey: "x", Provider: "x",
				Operation: "publish", PayloadFingerprint: "sha256:test", Status: status, SubmissionState: "unknown", RetrySafety: "never",
			})
		}
		require.NoError(t, test.plans.SettleXPost(t.Context(), operation))
		require.Equal(t, counted, test.xPosts("shop").Used-before, status)
	}
}

func TestPlannedPostsOnXHoldTheirPlace(t *testing.T) {
	t.Parallel()
	test := newPlanTest(t)
	test.plans.Sell(time.Time{})
	test.organization("shop", testNow)
	test.connect("shop", "x", "shop")
	test.subscribe("shop", StatusTrialing, Essentials)
	_, err := test.plans.AddXLinks(t.Context(), "shop", "txn_1", 2)
	require.NoError(t, err)
	soon, later := testNow.AddDate(0, 0, 3), testNow.AddDate(0, 0, TrialDays+6)

	// Nine parts wait: four in one thread, the others alone. One more has a
	// link, one is left to a person, one was sent, one comes after the trial.
	plan := func(id string, at time.Time, change func(*models.Rendition), parts ...string) {
		t.Helper()
		destination := &models.Rendition{
			ID: id, PublicationID: id, SocialAccountID: "shopshop", TargetKey: "x", Platform: "x", Profile: "post", Body: parts[0], Status: models.RenditionStatusScheduled,
		}
		if change != nil {
			change(destination)
		}
		test.insert(&models.Publication{
			ID: id, WorkspaceID: "ws-shop", CreatedByID: "owner", Status: models.PublicationStatusScheduled, ContentProfile: models.ContentProfileShortText,
			ScheduledAt: at, CreatedAt: testNow, UpdatedAt: testNow,
		}, destination)
		for position, body := range parts {
			segment := fmt.Sprintf("%s-%d", id, position)
			test.insert(
				&models.PublicationSegment{ID: segment, PublicationID: id, Position: position, Body: body, CreatedAt: testNow, UpdatedAt: testNow},
				&models.RenditionSegment{ID: segment, RenditionID: id, PublicationSegmentID: segment, Position: position, Body: body, CreatedAt: testNow, UpdatedAt: testNow},
			)
		}
	}
	plan("thread", soon, nil, "one", "two", "three", "four")
	for i := range 5 {
		plan(fmt.Sprintf("single-%d", i), soon, nil, "alone")
	}
	plan("linked", soon, nil, "Read https://example.com/news")
	plan("person", soon, func(destination *models.Rendition) { destination.DeliveryMode = models.DeliveryReminder }, "alone")
	plan("sent", soon, func(destination *models.Rendition) { destination.Status = models.RenditionStatusPublished }, "alone")
	plan("own-time", soon, func(destination *models.Rendition) { destination.ScheduleOverride = later }, "alone")

	check := func(publication, link string, posts int) error {
		asked := make([]XPost, posts)
		for i := range asked {
			asked[i] = XPost{At: soon, Link: link}
		}
		return test.plans.CheckXPosts(t.Context(), test.db, "ws-shop", publication, asked)
	}
	require.NoError(t, check("", "", 1))
	require.Error(t, check("", "", 2))
	require.NoError(t, check("thread", "", 5), "the post itself is not counted twice")
	require.NoError(t, check("", "https://example.com", 1))
	require.Error(t, check("", "https://example.com", 2))
	require.NoError(t, check("linked", "https://example.com", 2))
	require.NoError(t, test.onX("shop", "", "now"), "what goes out now does not wait for what is planned")
}
