package postmovoplanwatch

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/transactionalmail"
	"github.com/openpost/backend/internal/testdb"
)

var testNow = time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)

type mailbox struct{ mails []notifications.EmailMessage }

func (box *mailbox) DeliverNotificationEmail(_ context.Context, mail notifications.EmailMessage) error {
	box.mails = append(box.mails, mail)
	return nil
}

func (*mailbox) DeliverWorkspaceInvitationEmail(context.Context, transactionalmail.WorkspaceInvitationMessage) error {
	return nil
}

// watchTest has one organization in Taipei without a plan, and a channel.
type watchTest struct {
	*testing.T
	db      *bun.DB
	plans   *postmovoplans.Service
	mails   *notifications.Service
	box     *mailbox
	watch   *Service
	paddle  map[string]any
	resumed []string
	// mailsStay is the status a mail stays in instead of being delivered.
	mailsStay string
}

func newWatchTest(t *testing.T) *watchTest {
	t.Helper()
	test := &watchTest{T: t, db: testdb.New(t), box: &mailbox{}}
	test.insert(
		&models.User{ID: "owner", Email: "owner@example.test", CreatedAt: testNow},
		&models.Organization{ID: "org", Name: "One", CreatedByID: "owner", CreatedAt: testNow},
		&models.OrganizationMember{OrganizationID: "org", UserID: "owner", Role: models.OrganizationRoleOwner},
		&models.Workspace{ID: "ws", Name: "One", OrganizationID: "org", Timezone: "Asia/Taipei", CreatedAt: testNow},
	)
	test.connect("channel-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"data": test.paddle}))
	}))
	t.Cleanup(server.Close)
	test.plans = postmovoplans.NewService(test.db)
	test.plans.Sell(testNow.AddDate(-1, 0, 0))
	billing, err := postmovobilling.NewService(test.plans, postmovobilling.Config{
		APIKey: "key", APIBaseURL: server.URL, Environment: "sandbox", ClientToken: "token", WebhookSecret: "secret",
	})
	require.NoError(t, err)
	test.mails = notifications.NewService(test.db, notifications.Options{EmailDelivery: test.box, PublicURL: "https://app.example.test"})
	test.watch = New(test.db, test.plans, billing, test.mails, func(_ context.Context, channel string) error {
		test.resumed = append(test.resumed, channel)
		return nil
	})
	test.watch.now = func() time.Time { return testNow }
	return test
}

func (test *watchTest) insert(rows ...any) {
	test.Helper()
	for _, row := range rows {
		_, err := test.db.NewInsert().Model(row).Exec(test.Context())
		require.NoError(test, err)
	}
}

func (test *watchTest) connect(id string) {
	test.Helper()
	test.insert(&models.SocialAccount{ID: id, WorkspaceID: "ws", Platform: "threads", AccountID: id, Slug: id, AccessTokenEnc: []byte("token"), IsActive: true})
}

// subscribe stores a Team subscription the way its webhook does.
func (test *watchTest) subscribe(status, cycle string, renews time.Time) {
	test.Helper()
	test.paddle = map[string]any{
		"id": "sub", "status": status, "customer_id": "ctm", "currency_code": "USD", "updated_at": testNow.Format(time.RFC3339), "next_billed_at": renews.Format(time.RFC3339),
		"custom_data":      map[string]any{"organization_id": "org"},
		"items":            []any{map[string]any{"price": map[string]any{"custom_data": map[string]any{"postmovo_price": "team:" + cycle}}}},
		"next_transaction": map[string]any{"details": map[string]any{"totals": map[string]any{"grand_total": "4095"}}},
	}
	require.NoError(test, test.plans.ApplySubscription(test.Context(), "org", postmovoplans.Subscription{
		Store: postmovoplans.StorePaddle, ID: "sub", Status: status, UpdatedAt: testNow, RenewsAt: renews,
	}, postmovoplans.Team, cycle))
}

// look runs a job of the watch twice, as a repeated one, and delivers what it
// wrote. It returns every mail so far, but none that failed.
func (test *watchTest) look(jobType, payload string) []notifications.EmailMessage {
	test.Helper()
	for range 2 {
		require.NoError(test, test.watch.HandleJob(test.Context(), jobType, payload))
	}
	var jobs []models.Job
	require.NoError(test, test.db.NewSelect().Model(&jobs).Where("type = ?", notifications.JobTypeEmailDelivery).Scan(test.Context()))
	test.box.mails = nil
	for _, job := range jobs {
		status := cmp.Or(test.mailsStay, jobregistry.StatusCompleted)
		if job.Status == jobregistry.StatusFailed || job.Status == jobregistry.StatusCompleted {
			status = job.Status
		}
		if status == jobregistry.StatusCompleted {
			require.NoError(test, test.mails.HandleJob(test.Context(), job.Type, job.Payload))
		}
		_, err := test.db.NewUpdate().Model((*models.Job)(nil)).Set("status = ?", status).Where("id = ?", job.ID).Exec(test.Context())
		require.NoError(test, err)
	}
	return test.box.mails
}

func TestAMailComesTheDayBeforeATrialCostsMoney(t *testing.T) {
	t.Parallel()
	// In Taipei it is the next morning.
	soon := time.Date(2027, 1, 20, 20, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		language, cycle, title, body string
	}{
		"a month": {"", "monthly", "Your free trial ends on January 21, 2027", "The Team plan then costs $40.95 a month, tax included."},
		"a year":  {"zh-TW", "yearly", "你的免費試用將於 2027-01-21 結束", "之後 Team 方案每年收費 $40.95（含稅）。"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			watch := newWatchTest(t)
			_, err := watch.db.NewUpdate().Model((*models.User)(nil)).Set("language = ?", test.language).Where("id = 'owner'").Exec(t.Context())
			require.NoError(t, err)
			require.NoError(t, watch.plans.SetBillingEmail(t.Context(), "org", "bills@example.test"))
			watch.subscribe("trialing", test.cycle, soon)

			mails := watch.look(jobregistry.TypePostmovoPlanSweep, "{}")
			require.Len(t, mails, 1)
			require.Equal(t, "bills@example.test", mails[0].Recipient)
			require.Equal(t, test.title, mails[0].Title)
			require.Equal(t, test.body, mails[0].Body)
			require.Equal(t, "https://app.example.test/settings?tab=plans&workspace_id=ws", mails[0].ActionURL)
			require.Equal(t, "https://app.example.test/settings?tab=plans&workspace_id=ws&cancel=1", mails[0].SecondURL)
		})
	}
}

func TestNoMailWhenNothingIsAboutToBeCharged(t *testing.T) {
	t.Parallel()
	test := newWatchTest(t)
	quiet := func(why string) {
		t.Helper()
		require.Empty(t, test.look(jobregistry.TypePostmovoPlanSweep, "{}"), why)
	}
	quiet("there is no plan")
	test.subscribe("trialing", "monthly", testNow.Add(25*time.Hour))
	quiet("it is more than a day away")
	test.subscribe("active", "monthly", testNow.Add(time.Hour))
	quiet("a paid plan renews")

	test.subscribe("trialing", "monthly", testNow.Add(time.Hour))
	test.paddle["next_billed_at"] = testNow.Add(48 * time.Hour).Format(time.RFC3339)
	quiet("Paddle moved the first payment")
	standing, err := test.plans.Standing(t.Context(), "org")
	require.NoError(t, err)
	require.True(t, standing.TrialEndsAt.Equal(testNow.Add(48*time.Hour)))

	test.subscribe("trialing", "monthly", testNow.Add(time.Hour))
	test.paddle["scheduled_change"] = map[string]any{"action": "cancel", "effective_at": testNow.Add(time.Hour).Format(time.RFC3339)}
	quiet("the trial was canceled")
}

func TestWhoPaidHearsWhichPostsWait(t *testing.T) {
	t.Parallel()
	test := newWatchTest(t)
	const changed = `{"organization_id":"org"}`
	test.subscribe("active", "monthly", testNow.Add(time.Hour))
	require.Empty(t, test.look(jobregistry.TypePostmovoPlanChanged, changed), "the plan runs")
	test.subscribe("canceled", "monthly", testNow)
	require.Empty(t, test.look(jobregistry.TypePostmovoPlanChanged, changed), "nothing is planned")

	for id, status := range map[string]string{"planned": models.RenditionStatusScheduled, "draft": models.RenditionStatusDraft} {
		test.insert(
			&models.Publication{ID: id, WorkspaceID: "ws", CreatedByID: "owner", ContentProfile: models.ContentProfileShortText, Status: status},
			&models.Rendition{ID: id, PublicationID: id, SocialAccountID: "channel-1", Platform: "threads", Profile: models.ContentProfileShortText, Status: status},
		)
	}
	mails := test.look(jobregistry.TypePostmovoPlanChanged, changed)
	require.Len(t, mails, 1)
	require.Equal(t, "owner@example.test", mails[0].Recipient)
	require.Equal(t, "Your plan has ended", mails[0].Title)
	require.Contains(t, mails[0].Body, "Posts waiting for a plan: 1.")
	require.Equal(t, "Choose a plan", mails[0].ActionLabel)
}

func TestQueuesGoOnWhenAPlanPaysAgain(t *testing.T) {
	t.Parallel()
	test := newWatchTest(t)
	test.connect("channel-2")
	test.insert(
		&models.ChannelQueuePause{SocialAccountID: "channel-1", WorkspaceID: "ws", PausedAt: testNow},
		&models.ChannelQueuePause{SocialAccountID: "channel-2", WorkspaceID: "ws", PausedByID: "owner", PausedAt: testNow},
	)
	test.look(jobregistry.TypePostmovoPlanSweep, "{}")
	require.Empty(t, test.resumed, "nothing pays for it")

	test.subscribe("trialing", "monthly", testNow.AddDate(0, 0, 14))
	for _, job := range []struct{ kind, payload string }{
		{jobregistry.TypePostmovoPlanSweep, "{}"},
		{jobregistry.TypePostmovoPlanChanged, `{"organization_id":"org"}`},
	} {
		test.resumed = nil
		require.NoError(t, test.watch.HandleJob(t.Context(), job.kind, job.payload))
		require.Equal(t, []string{"channel-1"}, test.resumed, "a person paused the other one")
	}
	test.resumed = nil
	require.NoError(t, test.watch.HandleJob(t.Context(), jobregistry.TypePostmovoPlanChanged, `{"organization_id":"another"}`))
	require.Empty(t, test.resumed)
}
